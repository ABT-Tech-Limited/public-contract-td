// SPDX-License-Identifier: MIT
pragma solidity ~0.8.20;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {Pausable} from "@openzeppelin/contracts/utils/Pausable.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

interface ITokenMintable {
    function mint(address to, uint256 amount) external;
}

/**
 * @title TokenSwap
 * @dev Token swap contract: users pay specified tokens and receive newly minted tokens
 */
contract TokenSwap is Ownable, Pausable, ReentrancyGuard {
    using SafeERC20 for IERC20;

    // Payment token whitelist
    mapping(address => bool) public allowedPaymentTokens;
    
    // Swap rate for each payment token (amount of payment token needed for 1 target token)
    mapping(address => uint256) public swapPrices;
    
    // Target token to be minted
    address public targetToken;
    
    // Cumulative swap statistics
    mapping(address => uint256) public totalSwappedByToken;
    mapping(address => uint256) public userSwappedAmount;
    
    // Events
    event PricesUpdated(address[] tokens, uint256[] rates);
    event TokenSwapped(
        address indexed user,
        address indexed paymentToken,
        uint256 paymentAmount,
        uint256 mintedAmount
    );
    event PaymentTokenWithdrawn(address indexed token, uint256 amount, address indexed to);

    // Errors
    error TokenNotAllowed(address token);
    error InvalidAmount();
    error InvalidAddress();
    error LengthMismatch();

    constructor(address _targetToken, address _owner) Ownable(_owner) {
        if (_targetToken == address(0)) revert InvalidAddress();
        targetToken = _targetToken;
    }

    /**
     * @dev Batch update payment token prices
     * @param tokens Array of payment token addresses
     * @param rates Array of corresponding swap rates (rate=0 removes the token)
     */
    function updateAllPrices(address[] calldata tokens, uint256[] calldata rates) external onlyOwner {
        if (tokens.length != rates.length) revert LengthMismatch();

        for (uint256 i = 0; i < tokens.length; i++) {
            if (tokens[i] == address(0)) revert InvalidAddress();

            if (rates[i] == 0) {
                // Remove token when rate is 0
                allowedPaymentTokens[tokens[i]] = false;
                swapPrices[tokens[i]] = 0;
            } else {
                // Set or update token and its price
                allowedPaymentTokens[tokens[i]] = true;
                swapPrices[tokens[i]] = rates[i];
            }
        }

        emit PricesUpdated(tokens, rates);
    }

    /**
     * @dev Swap function: users pay tokens and receive minted tokens
     * @param paymentToken Payment token address
     * @param amount Payment token amount
     */
    function swap(address paymentToken, uint256 amount) external whenNotPaused nonReentrant {
        if (!allowedPaymentTokens[paymentToken]) revert TokenNotAllowed(paymentToken);
        if (amount == 0) revert InvalidAmount();

        // Calculate mint amount
        uint256 mintAmount = (amount * swapPrices[paymentToken]) / 1e18;
        if (mintAmount == 0) revert InvalidAmount();

        // Transfer payment tokens from user
        IERC20(paymentToken).safeTransferFrom(msg.sender, address(this), amount);

        // Mint new tokens to user
        ITokenMintable(targetToken).mint(msg.sender, mintAmount);

        // Update statistics
        totalSwappedByToken[paymentToken] += amount;
        userSwappedAmount[msg.sender] += mintAmount;

        emit TokenSwapped(msg.sender, paymentToken, amount, mintAmount);
    }

    /**
     * @dev Calculate swap amount
     * @param paymentToken Payment token address
     * @param amount Payment amount
     * @return mintAmount Amount to be minted
     */
    function calculateSwapAmount(address paymentToken, uint256 amount) 
        external 
        view 
        returns (uint256 mintAmount) 
    {
        if (!allowedPaymentTokens[paymentToken]) return 0;
        mintAmount = (amount * swapPrices[paymentToken]) / 1e18;
    }

    /**
     * @dev Withdraw payment tokens from contract
     * @param token Token address
     * @param to Recipient address
     */
    function withdrawPaymentToken(address token, address to) external onlyOwner {
        if (to == address(0)) revert InvalidAddress();

        uint256 balance = IERC20(token).balanceOf(address(this));
        if (balance > 0) {
            IERC20(token).safeTransfer(to, balance);
            emit PaymentTokenWithdrawn(token, balance, to);
        }
    }

    /**
     * @dev Pause contract
     */
    function pause() external onlyOwner {
        _pause();
    }

    /**
     * @dev Unpause contract
     */
    function unpause() external onlyOwner {
        _unpause();
    }
}