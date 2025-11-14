// SPDX-License-Identifier: MIT
pragma solidity ~0.8.20;

import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import {ERC20Pausable} from "@openzeppelin/contracts/token/ERC20/extensions/ERC20Pausable.sol";
import {ERC20Permit} from "@openzeppelin/contracts/token/ERC20/extensions/ERC20Permit.sol";
import {Multicall} from "@openzeppelin/contracts/utils/Multicall.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {AccessControl} from "./acl/AccessControl.sol";

contract Token is Multicall, ERC20, ERC20Pausable, ERC20Permit, Ownable, AccessControl {
    /// @dev Role for minting new tokens.
    bytes32 public constant MINT_ROLE = keccak256("MINT_ROLE");

    // State variables
    uint8 private immutable _decimals;
    uint256 public initialSupply;
    string private _metadata;
    AccessControlStorage private _accessControlStorage;

    // zero for unlimited supply
    uint256 private immutable _cap;
    uint256 private constant MAX_BATCH_SIZE = 100;

    /**
     * @dev Total supply cap has been exceeded.
     */
    error ERC20ExceededCap(uint256 increasedSupply, uint256 cap);

    /**
     * @dev The supplied cap is not a valid cap.
     */
    error ERC20InvalidCap(uint256 cap);

    /// @dev Mapping to track frozen accounts
    mapping(address => bool) private _frozenAccounts;

    /**
     * @dev Emitted when an account is frozen.
     * @param account The address of the frozen account.
     * @param freezer The address that froze the account.
     */
    event AccountFrozen(address indexed freezer, address[] account);

    /**
     * @dev Emitted when an account is unfrozen.
     * @param account The address of the unfrozen account.
     * @param unfreezer The address that unfroze the account.
     */
    event AccountUnfrozen(address indexed unfreezer, address[] account);

    /**
     * @dev Emitted when metadata is updated.
     * @param metadata The new metadata value.
     */
    event Metadata(string metadata);

    /**
     * @dev Emitted when an operation is attempted on a frozen account.
     * @param account The address of the frozen account.
     */
    error ERC20FrozenAccount(address account);
    error ExceedsMaximum(uint256 provided, uint256 maxAllowed);
    error InvalidDecimals(uint8 decimals);
    error InvalidRecipientAndAmount();

    constructor(
        string memory name_,
        string memory symbol_,
        uint8 decimals_,
        uint256 maxSupply_,
        uint256 initialSupply_,
        address tokenOwner,
        string memory metadata_
    ) ERC20(name_, symbol_) ERC20Permit(name_) Ownable(tokenOwner) {
        if (decimals_ > 18) {
            revert InvalidDecimals(decimals_);
        }
        _decimals = decimals_;
        initialSupply = initialSupply_;
        _metadata = metadata_;
        _cap = maxSupply_;

        if (initialSupply_ > 0) {
            _mint(tokenOwner, initialSupply_);
        }
    }

    /**
     * @dev Returns the cap on the token's total supply.
     */
    function cap() public view virtual returns (uint256) {
        return _cap;
    }

    function metadata() public view virtual returns (string memory) {
        return _metadata;
    }

    function setMetadata(string calldata metadata_) public onlyOwner {
        _metadata = metadata_;
        emit Metadata(metadata_);
    }

    function decimals() public view virtual override returns (uint8) {
        return _decimals;
    }

    function mint(address to, uint256 amount) external onlyRole(MINT_ROLE) whenNotPaused {
        if (isFrozen(to)) {
            revert ERC20FrozenAccount(to);
        }
        _mint(to, amount);
    }

    function burn(uint256 amount) public onlyOwner {
        _burn(_msgSender(), amount);
    }

    function transferOwnership(address newOwner) public override onlyOwner whenNotPaused {
        super.transferOwnership(newOwner);
    }

    function renounceOwnership() public override onlyOwner whenNotPaused {
        super.renounceOwnership();
    }

    function pause() external onlyOwner {
        _pause();
    }

    function unpause() external onlyOwner {
        _unpause();
    }

    /**
     * @dev Freezes an account, preventing transfers from it.
     * @param addresses The addresses of the account to freeze.
     */
    function freezeAccount(address[] calldata addresses) public virtual onlyOwner whenNotPaused {
        uint256 len = addresses.length;
        if (len > MAX_BATCH_SIZE) {
            revert ExceedsMaximum(len, MAX_BATCH_SIZE);
        }

        for (uint256 i = 0; i < len;) {
            _frozenAccounts[addresses[i]] = true;
            unchecked {
                i++;
            }
        }

        emit AccountFrozen(_msgSender(), addresses);
    }

    /**
     * @dev Unfreezes an account, allowing transfers from it.
     * @param addresses The addresses of the account to unfreeze.
     */
    function unfreezeAccount(address[] calldata addresses) public virtual onlyOwner whenNotPaused {
        uint256 len = addresses.length;
        if (len > MAX_BATCH_SIZE) {
            revert ExceedsMaximum(len, MAX_BATCH_SIZE);
        }

        for (uint256 i = 0; i < len;) {
            _frozenAccounts[addresses[i]] = false;
            unchecked {
                i++;
            }
        }
        emit AccountUnfrozen(_msgSender(), addresses);
    }

    /**
     * @dev Checks if an account is frozen.
     * @param account The account to check.
     * @return Whether the account is frozen.
     */
    function isFrozen(address account) public view returns (bool) {
        return _frozenAccounts[account];
    }

    function _checkTransfer(address from, address to) internal view {
        if (isFrozen(from)) {
            revert ERC20FrozenAccount(from);
        }
        if (isFrozen(to)) {
            revert ERC20FrozenAccount(to);
        }
    }

    function transfer(address to, uint256 amount) public virtual override whenNotPaused returns (bool) {
        _checkTransfer(_msgSender(), to);
        return super.transfer(to, amount);
    }

    function transferFrom(address from, address to, uint256 amount)
        public
        virtual
        override
        whenNotPaused
        returns (bool)
    {
        // Force transfer from frozen account
        if (isFrozen(from) && _msgSender() == owner()) {
            if (isFrozen(to)) {
                revert ERC20FrozenAccount(to);
            }
            super._transfer(from, to, amount);
            return true;
        }
        _checkTransfer(from, to);
        // Normal transfer
        return super.transferFrom(from, to, amount);
    }

    /**
     * @dev Batch transfer token to other addresses
     * @param toList - Transfer recipient address list
     * @param amountList - Transfer amount list
     * @dev ToList length must equal to AmountList length
     */
    function batchTransfer(address[] memory toList, uint256[] memory amountList) external whenNotPaused {
        uint256 len = toList.length;
        if (len != amountList.length) {
            revert InvalidRecipientAndAmount();
        }
        for (uint256 i = 0; i < len;) {
            transfer(toList[i], amountList[i]);
            unchecked {
                i++;
            }
        }
    }

    function _update(address from, address to, uint256 value)
        internal
        virtual
        override(ERC20, ERC20Pausable)
    {
        super._update(from, to, value);

        if (_cap > 0 && from == address(0)) {
            uint256 maxSupply = cap();
            uint256 supply = totalSupply();
            if (supply > maxSupply) {
                revert ERC20ExceededCap(supply, maxSupply);
            }
        }
    }

    ///////////// AccessControl /////////////

    function _isOwner(address account) internal view virtual override returns (bool) {
        return account == owner();
    }

    function _getAccessControlStorage() internal view virtual override returns (AccessControlStorage storage) {
        return _accessControlStorage;
    }

    /**
     * @dev The used nonce has been used.
     */
    error InvalidNonce(uint256 usedNonce);

    /// @dev Mapping to track used nonces
    /// @dev support parallel use of nonces
    mapping(address => mapping(uint256 => bool)) public nonces;

    function _useNonce(address owner, uint256 nonce) internal override returns (uint256) {
        if (nonces[owner][nonce]) {
            revert InvalidNonce(nonce);
        }
        nonces[owner][nonce] = true;
        return nonce;
    }

}
