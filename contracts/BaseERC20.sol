// SPDX-License-Identifier: MIT
pragma solidity ~0.8.20;

import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import {ERC20Pausable} from "@openzeppelin/contracts/token/ERC20/extensions/ERC20Pausable.sol";
import {ERC20Permit} from "@openzeppelin/contracts/token/ERC20/extensions/ERC20Permit.sol";
import {Multicall} from "@openzeppelin/contracts/utils/Multicall.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

contract BaseERC20 is Multicall, ERC20, ERC20Pausable, ERC20Permit, Ownable {
    mapping(address => bool) private _frozenAccounts;
    
    event Metadata(string metadata);
    event AccountFrozen(address indexed freezer, address[] account);
    event AccountUnfrozen(address indexed unfreezer, address[] account);

    constructor(
        string memory name,
        string memory symbol
    ) ERC20(name, symbol) ERC20Permit(name) Ownable(_msgSender()) {}

    function mint(address to, uint256 amount) public onlyOwner {
        _mint(to, amount);
    }

    function burn(uint256 amount) public {
        _burn(_msgSender(), amount);
    }

    function setMetadata(string calldata metadata_) public onlyOwner {
        emit Metadata(metadata_);
    }

    function freezeAccount(address[] calldata addresses) public virtual onlyOwner whenNotPaused {
        emit AccountFrozen(_msgSender(), addresses);
    }

    function unfreezeAccount(address[] calldata addresses) public virtual onlyOwner whenNotPaused {
        emit AccountUnfrozen(_msgSender(), addresses);
    }

    function isFrozen(address account) public view returns (bool) {
        return _frozenAccounts[account];
    }

    function transferFrom(
        address from,
        address to,
        uint256 amount
    ) public override returns (bool) {
        address spender = _msgSender();
        _spendAllowance(from, spender, amount);
        _transfer(from, to, amount);
        return true;
    }

    function pause() external{
        _pause();
    }

    function unpause() external {
        _unpause();
    }

    function _update(
        address from,
        address to,
        uint256 value
    ) internal override(ERC20, ERC20Pausable) {
        super._update(from, to, value);
    }
}
