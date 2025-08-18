// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "../acl/AccessControl.sol";
import "@openzeppelin/contracts/access/Ownable.sol";

contract AccessControlMock is AccessControl, Ownable {
    AccessControlStorage private _accessControlStorage;
    
    constructor(address owner) Ownable(owner) {}
    
    function _isOwner(address account) internal view override returns (bool) {
        return account == owner();
    }
    
    function _getAccessControlStorage() internal view override returns (AccessControlStorage storage) {
        return _accessControlStorage;
    }
    
    // 测试用的受保护函数
    bytes32 public constant TEST_ROLE = keccak256("TEST_ROLE");
    
    function protectedFunction() public view onlyRole(TEST_ROLE) returns (bool) {
        return true;
    }
}