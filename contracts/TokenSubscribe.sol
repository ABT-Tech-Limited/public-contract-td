// SPDX-License-Identifier: MIT
pragma solidity ~0.8.20;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {Pausable} from "@openzeppelin/contracts/utils/Pausable.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";
import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import {Address} from "@openzeppelin/contracts/utils/Address.sol";

interface IToken {
    function mint(address to, uint256 amount) external;
    function grantRoleBySignature(
        string calldata roleString,
        address target,
        uint256 deadline,
        uint256 nonce,
        bytes calldata signature,
        address signer
    ) external;
}

/**
 * @title TokenSubscribe
 * @dev Token subscribe contract: users pay specified tokens and receive newly minted tokens with EIP712 signature authorization
 */
contract TokenSubscribe is Ownable, Pausable, ReentrancyGuard, EIP712 {
    using SafeERC20 for IERC20;

    struct ExchangeRule {
        address paymentToken; // address(0) for ETH
        uint256 paymentBaseUnit; // Minimum payment unit required
        uint256 amountPerUnit; // Target token amount per payment unit
    }

    struct SubscribePermit {
        uint256 deadline;
        uint256 nonce;
        address paymentToken;
        uint256 paymentAmount;
        address subscriber;
    }

    // Exchange rules array
    ExchangeRule[] public exchangeRules;
    
    // Mapping from payment token to rule index (for efficiency)
    mapping(address => uint256) private paymentTokenToRuleIndex;
    mapping(address => bool) public isPaymentTokenActive;
    
    // Target token to be minted
    address public immutable targetToken;
    
    // Recipient address for payments
    address public recipient;
    
    // Authorized signer for permits
    address public authorizedSigner;
    
    // Mapping to track used nonces
    mapping(uint256 => bool) public usedNonces;
    
    // EIP712 type hash
    bytes32 private constant SUBSCRIBE_PERMIT_TYPEHASH = keccak256(
        "SubscribePermit(uint256 deadline,uint256 nonce,address paymentToken,uint256 paymentAmount,address subscriber)"
    );
    
    // Cumulative subscribe statistics
    mapping(address => uint256) public totalSubscribedByToken;
    mapping(address => uint256) public userSubscribedAmount;
    
    // Events
    event ExchangeRulesUpdated(ExchangeRule[] rules);
    event TokenSubscribed(
        address indexed user,
        address indexed targetToken,
        address indexed paymentToken,
        uint256 paymentAmount,
        uint256 mintedAmount,
        uint256 nonce
    );
    event RecipientUpdated(address indexed oldRecipient, address indexed newRecipient);
    event AuthorizedSignerUpdated(address indexed oldSigner, address indexed newSigner);

    // Errors
    error TokenNotAllowed(address token);
    error InvalidAmount();
    error InvalidAddress();
    error NotMultipleOfBaseUnit();
    error ETHTransferFailed();
    error RuleNotFound();
    error ExpiredDeadline();
    error InvalidNonce();
    error InvalidSignature();
    error UnauthorizedCaller();

    constructor(
        address _targetToken,
        address _recipient,
        address _authorizedSigner,
        ExchangeRule[] memory _exchangeRules,
        address _owner
    ) Ownable(_owner) EIP712("TokenSubscribe", "1") {
        if (_targetToken == address(0) || _recipient == address(0) || _authorizedSigner == address(0)) revert InvalidAddress();
        if (_exchangeRules.length == 0) revert InvalidAmount();
        
        targetToken = _targetToken;
        recipient = _recipient;
        authorizedSigner = _authorizedSigner;

        // Initialize exchange rules
        _setExchangeRules(_exchangeRules);
    }

    function grantTokenRoleBySignature(string calldata roleString, uint256 deadline, uint256 nonce, bytes calldata signature, address signer) external {
        IToken(targetToken).grantRoleBySignature(roleString, address(this), deadline, nonce, signature, signer);
    }

    /**
     * @dev Subscribe function: users pay ETH and receive minted tokens with signature authorization
     * @param permit The subscription permit data
     * @param signature The EIP712 signature from authorized signer
     */
    function subscribeWithETH(
        SubscribePermit calldata permit,
        bytes calldata signature
    ) external payable whenNotPaused nonReentrant {
        // Verify ETH payment specific checks
        if (permit.paymentToken != address(0)) revert TokenNotAllowed(permit.paymentToken);
        if (msg.value != permit.paymentAmount || msg.value == 0) revert InvalidAmount();
        
        // Common subscription logic
        uint256 mintAmount = _processSubscription(permit, signature, msg.value);
        
        // ETH-specific interaction: Transfer ETH to recipient
        (bool success, ) = recipient.call{value: msg.value}("");
        if (!success) revert ETHTransferFailed();
        
        // Mint target tokens to user
        IToken(targetToken).mint(msg.sender, mintAmount);
        
        emit TokenSubscribed(msg.sender, targetToken, address(0), msg.value, mintAmount, permit.nonce);
    }
    
    /**
     * @dev Subscribe function: users pay ERC20 tokens and receive minted tokens with signature authorization
     * @param permit The subscription permit data
     * @param signature The EIP712 signature from authorized signer
     */
    function subscribeWithToken(
        SubscribePermit calldata permit,
        bytes calldata signature
    ) external whenNotPaused nonReentrant {
        // Verify token payment specific checks
        if (permit.paymentToken == address(0)) revert TokenNotAllowed(permit.paymentToken);
        if (permit.paymentAmount == 0) revert InvalidAmount();
        
        // Common subscription logic
        uint256 mintAmount = _processSubscription(permit, signature, permit.paymentAmount);
        
        // Token-specific interaction: Transfer payment tokens from user to recipient
        IERC20(permit.paymentToken).safeTransferFrom(msg.sender, recipient, permit.paymentAmount);
        
        // Mint target tokens to user
        IToken(targetToken).mint(msg.sender, mintAmount);
        
        emit TokenSubscribed(msg.sender, targetToken, permit.paymentToken, permit.paymentAmount, mintAmount, permit.nonce);
    }

    /**
     * @dev Check if a permit signature is valid
     * @param permit The subscription permit data
     * @param signature The EIP712 signature
     * @return isValid True if signature is valid and not expired
     */
    function isValidPermit(
        SubscribePermit calldata permit,
        bytes calldata signature
    ) external view returns (bool isValid) {
        // Check deadline
        if (block.timestamp > permit.deadline) return false;
        
        // Check nonce
        if (usedNonces[permit.nonce]) return false;
        
        // Verify EIP712 signature
        bytes32 hash = getPermitTypedDataHash(permit);
        address signer = ECDSA.recover(hash, signature);
        
        return signer == authorizedSigner;
    }
    
    /**
     * @dev Get the EIP712 domain separator
     * @return domainSeparator The domain separator for this contract
     */
    function getDomainSeparator() external view returns (bytes32 domainSeparator) {
        return _domainSeparatorV4();
    }
    
    /**
     * @dev Get the typed data hash for a permit
     * @param permit The subscription permit data
     * @return typedDataHash The EIP712 typed data hash
     */
    function getPermitTypedDataHash(
        SubscribePermit calldata permit
    ) public view returns (bytes32 typedDataHash) {
        bytes32 structHash = _getPermitStructHash(permit);
        return _hashTypedDataV4(structHash);
    }
    
    /**
     * @dev Calculate subscribe amount
     * @param paymentToken Payment token address (address(0) for ETH)
     * @param amount Payment amount
     * @return mintAmount Amount to be minted
     */
    function calculateSubscribeAmount(address paymentToken, uint256 amount) 
        external 
        view 
        returns (uint256 mintAmount) 
    {
        if (!isPaymentTokenActive[paymentToken]) return 0;
        
        ExchangeRule memory rule = exchangeRules[paymentTokenToRuleIndex[paymentToken]];
        
        if (amount % rule.paymentBaseUnit != 0) return 0;
        
        uint256 units = amount / rule.paymentBaseUnit;
        mintAmount = units * rule.amountPerUnit;
    }
    
    /**
     * @dev Get exchange rule by payment token
     * @param paymentToken Payment token address (address(0) for ETH)
     * @return rule Exchange rule
     */
    function getExchangeRule(address paymentToken) external view returns (ExchangeRule memory rule) {
        if (!isPaymentTokenActive[paymentToken]) revert RuleNotFound();
        rule = exchangeRules[paymentTokenToRuleIndex[paymentToken]];
    }
    
    /**
     * @dev Get all exchange rules
     * @return rules All exchange rules
     */
    function getAllExchangeRules() external view returns (ExchangeRule[] memory) {
        return exchangeRules;
    }
    
    /**
     * @dev Update recipient address
     * @param _recipient New recipient address
     */
    function updateRecipient(address _recipient) external onlyOwner {
        if (_recipient == address(0)) revert InvalidAddress();
        address oldRecipient = recipient;
        recipient = _recipient;
        emit RecipientUpdated(oldRecipient, _recipient);
    }
    
    /**
     * @dev Update authorized signer address
     * @param _authorizedSigner New authorized signer address
     */
    function updateAuthorizedSigner(address _authorizedSigner) external onlyOwner {
        if (_authorizedSigner == address(0)) revert InvalidAddress();
        address oldSigner = authorizedSigner;
        authorizedSigner = _authorizedSigner;
        emit AuthorizedSignerUpdated(oldSigner, _authorizedSigner);
    }
    
    /**
     * @dev Internal function to process common subscription logic
     * @param permit The subscription permit data
     * @param signature The EIP712 signature
     * @param actualAmount The actual payment amount (for validation)
     * @return mintAmount Amount of tokens to be minted
     */
    function _processSubscription(
        SubscribePermit calldata permit,
        bytes calldata signature,
        uint256 actualAmount
    ) private returns (uint256 mintAmount) {
        // CHECKS: Verify signature and permit
        _verifyPermit(permit, signature);
        
        // Verify common conditions
        if (permit.subscriber != msg.sender) revert UnauthorizedCaller();
        if (actualAmount != permit.paymentAmount) revert InvalidAmount();
        if (!isPaymentTokenActive[permit.paymentToken]) revert TokenNotAllowed(permit.paymentToken);
        
        ExchangeRule memory rule = exchangeRules[paymentTokenToRuleIndex[permit.paymentToken]];
        
        // Check if payment is multiple of base unit
        if (actualAmount % rule.paymentBaseUnit != 0) revert NotMultipleOfBaseUnit();
        
        uint256 units = actualAmount / rule.paymentBaseUnit;
        mintAmount = units * rule.amountPerUnit;
        
        // EFFECTS: Mark nonce as used and update statistics
        usedNonces[permit.nonce] = true;
        totalSubscribedByToken[permit.paymentToken] += actualAmount;
        userSubscribedAmount[msg.sender] += mintAmount;
    }
    
    /**
     * @dev Internal function to compute the struct hash for a permit
     * @param permit The subscription permit data
     * @return structHash The keccak256 hash of the permit struct
     */
    function _getPermitStructHash(
        SubscribePermit calldata permit
    ) private pure returns (bytes32 structHash) {
        structHash = keccak256(
            abi.encode(
                SUBSCRIBE_PERMIT_TYPEHASH,
                permit.deadline,
                permit.nonce,
                permit.paymentToken,
                permit.paymentAmount,
                permit.subscriber
            )
        );
    }
    
    /**
     * @dev Internal function to verify EIP712 permit signature without consuming nonce
     * @param permit The subscription permit data
     * @param signature The EIP712 signature
     */
    function _verifyPermit(
        SubscribePermit calldata permit,
        bytes calldata signature
    ) internal view {
        // Check deadline
        if (block.timestamp > permit.deadline) revert ExpiredDeadline();
        
        // Check nonce
        if (usedNonces[permit.nonce]) revert InvalidNonce();
        
        // Verify EIP712 signature
        bytes32 hash = getPermitTypedDataHash(permit);
        address signer = ECDSA.recover(hash, signature);
        
        if (signer != authorizedSigner) revert InvalidSignature();
    }
    
    /**
     * @dev Update exchange rules
     * @param _exchangeRules New exchange rules
     */
    function updateExchangeRules(ExchangeRule[] memory _exchangeRules) external onlyOwner {
        if (_exchangeRules.length == 0) revert InvalidAmount();
        _setExchangeRules(_exchangeRules);
        emit ExchangeRulesUpdated(_exchangeRules);
    }
    
    /**
     * @dev Internal function to set exchange rules
     * @param _exchangeRules Exchange rules to set
     */
    function _setExchangeRules(ExchangeRule[] memory _exchangeRules) private {
        // Clear existing rules
        for (uint256 i = 0; i < exchangeRules.length;) {
            isPaymentTokenActive[exchangeRules[i].paymentToken] = false;
            delete paymentTokenToRuleIndex[exchangeRules[i].paymentToken];
            unchecked { i++; }
        }
        delete exchangeRules;
        
        // Set new rules
        for (uint256 i = 0; i < _exchangeRules.length;) {
            ExchangeRule memory rule = _exchangeRules[i];
            if (rule.paymentBaseUnit == 0 || rule.amountPerUnit == 0) {
                revert InvalidAmount();
            }
            if (isPaymentTokenActive[rule.paymentToken]) {
                revert TokenNotAllowed(rule.paymentToken); // Duplicate token
            }
            
            exchangeRules.push(rule);
            paymentTokenToRuleIndex[rule.paymentToken] = i;
            isPaymentTokenActive[rule.paymentToken] = true;
            unchecked { i++; }
        }
    }
    
    /**
     * @dev Pause contract operations (onlyOwner)
     */
    function pause() external onlyOwner {
        _pause();
    }

    /**
     * @dev Unpause contract operations (onlyOwner)
     */
    function unpause() external onlyOwner {
        _unpause();
    }
    
    /**
     * @dev Fallback function to reject direct ETH transfers
     * @notice Use subscribeWithETH() function instead
     */
    receive() external payable {
        revert("Use subscribeWithETH() function");
    }
}