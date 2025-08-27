// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {Context} from "@openzeppelin/contracts/utils/Context.sol";
import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";

abstract contract AccessControl is Context, EIP712 {
    /// @custom:storage-location erc7201:eth.storage.AccessControl
    struct AccessControlStorage {
        mapping(bytes32 => mapping(address => bool)) roles;
    }

    // EIP712 type hash for role operations
    bytes32 private constant ROLE_PERMIT_TYPEHASH =
        keccak256("RolePermit(uint8 operationType,bytes32 role,address target,uint256 deadline,uint256 nonce)");

    /// @dev the role that can manage the access control
    bytes32 public constant MANAGE_ROLE = keccak256("MANAGE_ROLE");

    /// @dev Operation types for role permits
    uint8 public constant GRANT_OPERATION = 0;
    uint8 public constant REVOKE_OPERATION = 1;

    /**
     * @dev Role grant event
     * @param role The role being granted
     * @param account The address of the account receiving the role
     * @param operator The address of the operator granting the role
     */
    event RoleGranted(bytes32 indexed role, address indexed account, address indexed operator);

    /**
     * @dev Role revocation event
     * @param role The role being revoked
     * @param account The address of the account whose role is being revoked
     * @param operator The address of the operator revoking the role
     */
    event RoleRevoked(bytes32 indexed role, address indexed account, address indexed operator);

    /**
     * @dev Unauthorized account error
     * @param account The address of the account attempting to perform the operation
     * @param neededRole The required role permission
     */
    error AccessControlUnauthorizedAccount(address account, bytes32 neededRole);

    /**
     * @dev Invalid signature error
     * @param expectedSigner The expected signer address
     * @param actualSigner The actual recovered signer address
     */
    error AccessControlInvalidSignature(address expectedSigner, address actualSigner);

    /**
     * @dev Expired deadline error
     */
    error ExpiredDeadline();

    /**
     * @dev if the caller is not the owner, it will check if the caller has the specified role
     * @param role The role to check
     */
    modifier onlyRole(bytes32 role) {
        address sender = _msgSender();
        if (!hasRole(role, sender)) {
            revert AccessControlUnauthorizedAccount(sender, role);
        }
        _;
    }

    function _isOwner(address account) internal view virtual returns (bool);

    function _getAccessControlStorage() internal view virtual returns (AccessControlStorage storage);

    function _useNonce(address signer, uint256 nonce) internal virtual returns (uint256 current);

    /**
     * @dev Checks if an account has a specific role
     * @param role The role identifier
     * @param account The address to check
     * @return Returns true if the account has the role, false otherwise
     */
    function hasRole(bytes32 role, address account) public view virtual returns (bool) {
        return _isOwner(account) || _getAccessControlStorage().roles[role][account];
    }

    /**
     * @dev Grants a role to an account
     * @param role The role identifier to grant
     * @param account The address of the account receiving the role
     * @notice Only accounts with the admin role can call this function
     */
    function grantRole(bytes32 role, address account) public virtual onlyRole(MANAGE_ROLE) {
        _grantRole(role, account, _msgSender());
    }

    /**
     * @dev Revokes a role from an account
     * @param role The role identifier to revoke
     * @param account The address of the account whose role is being revoked
     * @notice Only accounts with the admin role can call this function
     */
    function revokeRole(bytes32 role, address account) public virtual onlyRole(MANAGE_ROLE) {
        _revokeRole(role, account, _msgSender());
    }

    /**
     * @dev Grants a role to an account using signature
     * @param roleString The role identifier string to grant (for user-friendly signing)
     * @param target The address of the account receiving the role
     * @param deadline The deadline timestamp for the signature
     * @param signature The signature bytes
     * @param signer The address of the signer (to use correct nonce)
     * @notice The signature must be from an account with MANAGE_ROLE
     */
    function grantRoleBySignature(
        string memory roleString,
        address target,
        uint256 deadline,
        uint256 nonce,
        bytes memory signature,
        address signer
    ) public virtual {
        bytes32 role = _validateRoleSignature(GRANT_OPERATION, roleString, target, deadline, nonce, signature, signer);
        _grantRole(role, target, signer);
    }

    /**
     * @dev Revokes a role from an account using signature
     * @param roleString The role identifier string to revoke (for user-friendly signing)
     * @param target The address of the account whose role is being revoked
     * @param deadline The deadline timestamp for the signature
     * @param signature The signature bytes
     * @param signer The address of the signer (to use correct nonce)
     * @notice The signature must be from an account with MANAGE_ROLE
     */
    function revokeRoleBySignature(
        string memory roleString,
        address target,
        uint256 deadline,
        uint256 nonce,
        bytes memory signature,
        address signer
    ) public virtual {
        bytes32 role = _validateRoleSignature(REVOKE_OPERATION, roleString, target, deadline, nonce, signature, signer);
        _revokeRole(role, target, signer);
    }

    function _validateRoleSignature(
        uint8 operationType,
        string memory roleString,
        address target,
        uint256 deadline,
        uint256 nonce,
        bytes memory signature,
        address signer
    ) private returns (bytes32 role) {
        if (block.timestamp > deadline) {
            revert ExpiredDeadline();
        }

        role = keccak256(bytes(roleString));
        bytes32 structHash =
            keccak256(abi.encode(ROLE_PERMIT_TYPEHASH, operationType, role, target, deadline, _useNonce(signer, nonce)));

        address recoveredSigner = ECDSA.recover(_hashTypedDataV4(structHash), signature);

        if (recoveredSigner != signer) {
            revert AccessControlInvalidSignature(signer, recoveredSigner);
        }

        if (!hasRole(MANAGE_ROLE, signer)) {
            revert AccessControlUnauthorizedAccount(signer, MANAGE_ROLE);
        }
    }

    function _grantRole(bytes32 role, address account, address operator) internal virtual {
        mapping(address => bool) storage roleMembers = _getAccessControlStorage().roles[role];
        if (roleMembers[account]) {
            return;
        }
        roleMembers[account] = true;
        emit RoleGranted(role, account, operator);
    }

    function _revokeRole(bytes32 role, address account, address operator) internal virtual {
        mapping(address => bool) storage roleMembers = _getAccessControlStorage().roles[role];
        if (!roleMembers[account]) {
            return;
        }
        roleMembers[account] = false;
        emit RoleRevoked(role, account, operator);
    }
}
