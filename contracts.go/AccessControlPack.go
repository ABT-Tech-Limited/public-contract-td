// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package accesspack

import (
	"bytes"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = bytes.Equal
	_ = errors.New
	_ = big.NewInt
	_ = common.Big1
	_ = types.BloomLookup
	_ = abi.ConvertType
)

// AccessControlMetaData contains all meta data concerning the AccessControl contract.
var AccessControlMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"expectedSigner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"actualSigner\",\"type\":\"address\"}],\"name\":\"AccessControlInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ECDSAInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"ECDSAInvalidSignatureLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"ECDSAInvalidSignatureS\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpiredDeadline\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidShortString\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"str\",\"type\":\"string\"}],\"name\":\"StringTooLong\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"GRANT_OPERATION\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MANAGE_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"REVOKE_OPERATION\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"roleString\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"grantRoleBySignature\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"roleString\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"revokeRoleBySignature\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "AccessControl",
}

// AccessControl is an auto generated Go binding around an Ethereum contract.
type AccessControl struct {
	abi abi.ABI
}

// NewAccessControl creates a new instance of AccessControl.
func NewAccessControl() *AccessControl {
	parsed, err := AccessControlMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &AccessControl{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *AccessControl) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackGRANTOPERATION is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfb06b36b.
//
// Solidity: function GRANT_OPERATION() view returns(bytes32)
func (accessControl *AccessControl) PackGRANTOPERATION() []byte {
	enc, err := accessControl.abi.Pack("GRANT_OPERATION")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackGRANTOPERATION is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfb06b36b.
//
// Solidity: function GRANT_OPERATION() view returns(bytes32)
func (accessControl *AccessControl) UnpackGRANTOPERATION(data []byte) ([32]byte, error) {
	out, err := accessControl.abi.Unpack("GRANT_OPERATION", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, err
}

// PackMANAGEROLE is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x60a4b76a.
//
// Solidity: function MANAGE_ROLE() view returns(bytes32)
func (accessControl *AccessControl) PackMANAGEROLE() []byte {
	enc, err := accessControl.abi.Pack("MANAGE_ROLE")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackMANAGEROLE is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x60a4b76a.
//
// Solidity: function MANAGE_ROLE() view returns(bytes32)
func (accessControl *AccessControl) UnpackMANAGEROLE(data []byte) ([32]byte, error) {
	out, err := accessControl.abi.Unpack("MANAGE_ROLE", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, err
}

// PackREVOKEOPERATION is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8416e81d.
//
// Solidity: function REVOKE_OPERATION() view returns(bytes32)
func (accessControl *AccessControl) PackREVOKEOPERATION() []byte {
	enc, err := accessControl.abi.Pack("REVOKE_OPERATION")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackREVOKEOPERATION is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8416e81d.
//
// Solidity: function REVOKE_OPERATION() view returns(bytes32)
func (accessControl *AccessControl) UnpackREVOKEOPERATION(data []byte) ([32]byte, error) {
	out, err := accessControl.abi.Unpack("REVOKE_OPERATION", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, err
}

// PackAccessControlEip712Domain is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (accessControl *AccessControl) PackAccessControlEip712Domain() []byte {
	enc, err := accessControl.abi.Pack("eip712Domain")
	if err != nil {
		panic(err)
	}
	return enc
}

// AccessControlEip712DomainOutput serves as a container for the return parameters of contract
// method AccessControlEip712Domain.
type AccessControlEip712DomainOutput struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}

// UnpackAccessControlEip712Domain is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (accessControl *AccessControl) UnpackAccessControlEip712Domain(data []byte) (AccessControlEip712DomainOutput, error) {
	out, err := accessControl.abi.Unpack("eip712Domain", data)
	outstruct := new(AccessControlEip712DomainOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Fields = *abi.ConvertType(out[0], new([1]byte)).(*[1]byte)
	outstruct.Name = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Version = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.ChainId = abi.ConvertType(out[3], new(big.Int)).(*big.Int)
	outstruct.VerifyingContract = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	outstruct.Salt = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)
	outstruct.Extensions = *abi.ConvertType(out[6], new([]*big.Int)).(*[]*big.Int)
	return *outstruct, err

}

// PackGrantRole is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (accessControl *AccessControl) PackGrantRole(role [32]byte, account common.Address) []byte {
	enc, err := accessControl.abi.Pack("grantRole", role, account)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGrantRoleBySignature is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd61d2671.
//
// Solidity: function grantRoleBySignature(string roleString, address target, uint256 deadline, uint256 nonce, bytes signature, address signer) returns()
func (accessControl *AccessControl) PackGrantRoleBySignature(roleString string, target common.Address, deadline *big.Int, nonce *big.Int, signature []byte, signer common.Address) []byte {
	enc, err := accessControl.abi.Pack("grantRoleBySignature", roleString, target, deadline, nonce, signature, signer)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackHasRole is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (accessControl *AccessControl) PackHasRole(role [32]byte, account common.Address) []byte {
	enc, err := accessControl.abi.Pack("hasRole", role, account)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackHasRole is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (accessControl *AccessControl) UnpackHasRole(data []byte) (bool, error) {
	out, err := accessControl.abi.Unpack("hasRole", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, err
}

// PackRevokeRole is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (accessControl *AccessControl) PackRevokeRole(role [32]byte, account common.Address) []byte {
	enc, err := accessControl.abi.Pack("revokeRole", role, account)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackRevokeRoleBySignature is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe0f09f78.
//
// Solidity: function revokeRoleBySignature(string roleString, address target, uint256 deadline, uint256 nonce, bytes signature, address signer) returns()
func (accessControl *AccessControl) PackRevokeRoleBySignature(roleString string, target common.Address, deadline *big.Int, nonce *big.Int, signature []byte, signer common.Address) []byte {
	enc, err := accessControl.abi.Pack("revokeRoleBySignature", roleString, target, deadline, nonce, signature, signer)
	if err != nil {
		panic(err)
	}
	return enc
}

// AccessControlEIP712DomainChanged represents a EIP712DomainChanged event raised by the AccessControl contract.
type AccessControlEIP712DomainChanged struct {
	Raw *types.Log // Blockchain specific contextual infos
}

const AccessControlEIP712DomainChangedEventName = "EIP712DomainChanged"

// ContractEventName returns the user-defined event name.
func (AccessControlEIP712DomainChanged) ContractEventName() string {
	return AccessControlEIP712DomainChangedEventName
}

// UnpackEIP712DomainChangedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EIP712DomainChanged()
func (accessControl *AccessControl) UnpackEIP712DomainChangedEvent(log *types.Log) (*AccessControlEIP712DomainChanged, error) {
	event := "EIP712DomainChanged"
	if log.Topics[0] != accessControl.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(AccessControlEIP712DomainChanged)
	if len(log.Data) > 0 {
		if err := accessControl.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range accessControl.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// AccessControlRoleGranted represents a RoleGranted event raised by the AccessControl contract.
type AccessControlRoleGranted struct {
	Role     [32]byte
	Account  common.Address
	Operator common.Address
	Raw      *types.Log // Blockchain specific contextual infos
}

const AccessControlRoleGrantedEventName = "RoleGranted"

// ContractEventName returns the user-defined event name.
func (AccessControlRoleGranted) ContractEventName() string {
	return AccessControlRoleGrantedEventName
}

// UnpackRoleGrantedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed operator)
func (accessControl *AccessControl) UnpackRoleGrantedEvent(log *types.Log) (*AccessControlRoleGranted, error) {
	event := "RoleGranted"
	if log.Topics[0] != accessControl.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(AccessControlRoleGranted)
	if len(log.Data) > 0 {
		if err := accessControl.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range accessControl.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// AccessControlRoleRevoked represents a RoleRevoked event raised by the AccessControl contract.
type AccessControlRoleRevoked struct {
	Role     [32]byte
	Account  common.Address
	Operator common.Address
	Raw      *types.Log // Blockchain specific contextual infos
}

const AccessControlRoleRevokedEventName = "RoleRevoked"

// ContractEventName returns the user-defined event name.
func (AccessControlRoleRevoked) ContractEventName() string {
	return AccessControlRoleRevokedEventName
}

// UnpackRoleRevokedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed operator)
func (accessControl *AccessControl) UnpackRoleRevokedEvent(log *types.Log) (*AccessControlRoleRevoked, error) {
	event := "RoleRevoked"
	if log.Topics[0] != accessControl.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(AccessControlRoleRevoked)
	if len(log.Data) > 0 {
		if err := accessControl.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range accessControl.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (accessControl *AccessControl) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], accessControl.abi.Errors["AccessControlInvalidSignature"].ID.Bytes()[:4]) {
		return accessControl.UnpackAccessControlInvalidSignatureError(raw[4:])
	}
	if bytes.Equal(raw[:4], accessControl.abi.Errors["AccessControlUnauthorizedAccount"].ID.Bytes()[:4]) {
		return accessControl.UnpackAccessControlUnauthorizedAccountError(raw[4:])
	}
	if bytes.Equal(raw[:4], accessControl.abi.Errors["ECDSAInvalidSignature"].ID.Bytes()[:4]) {
		return accessControl.UnpackECDSAInvalidSignatureError(raw[4:])
	}
	if bytes.Equal(raw[:4], accessControl.abi.Errors["ECDSAInvalidSignatureLength"].ID.Bytes()[:4]) {
		return accessControl.UnpackECDSAInvalidSignatureLengthError(raw[4:])
	}
	if bytes.Equal(raw[:4], accessControl.abi.Errors["ECDSAInvalidSignatureS"].ID.Bytes()[:4]) {
		return accessControl.UnpackECDSAInvalidSignatureSError(raw[4:])
	}
	if bytes.Equal(raw[:4], accessControl.abi.Errors["ExpiredDeadline"].ID.Bytes()[:4]) {
		return accessControl.UnpackExpiredDeadlineError(raw[4:])
	}
	if bytes.Equal(raw[:4], accessControl.abi.Errors["InvalidShortString"].ID.Bytes()[:4]) {
		return accessControl.UnpackInvalidShortStringError(raw[4:])
	}
	if bytes.Equal(raw[:4], accessControl.abi.Errors["StringTooLong"].ID.Bytes()[:4]) {
		return accessControl.UnpackStringTooLongError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// AccessControlAccessControlInvalidSignature represents a AccessControlInvalidSignature error raised by the AccessControl contract.
type AccessControlAccessControlInvalidSignature struct {
	ExpectedSigner common.Address
	ActualSigner   common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error AccessControlInvalidSignature(address expectedSigner, address actualSigner)
func AccessControlAccessControlInvalidSignatureErrorID() common.Hash {
	return common.HexToHash("0x3a145c3e3b7493d114e5f20170f8b28126d98d0da5d67c9f8f15bb71ce7752c9")
}

// UnpackAccessControlInvalidSignatureError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error AccessControlInvalidSignature(address expectedSigner, address actualSigner)
func (accessControl *AccessControl) UnpackAccessControlInvalidSignatureError(raw []byte) (*AccessControlAccessControlInvalidSignature, error) {
	out := new(AccessControlAccessControlInvalidSignature)
	if err := accessControl.abi.UnpackIntoInterface(out, "AccessControlInvalidSignature", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// AccessControlAccessControlUnauthorizedAccount represents a AccessControlUnauthorizedAccount error raised by the AccessControl contract.
type AccessControlAccessControlUnauthorizedAccount struct {
	Account    common.Address
	NeededRole [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error AccessControlUnauthorizedAccount(address account, bytes32 neededRole)
func AccessControlAccessControlUnauthorizedAccountErrorID() common.Hash {
	return common.HexToHash("0xe2517d3fbfae6f8515ef5ff1ccedc3933ab0cbbda0b492c06eb54ad10ef03b3e")
}

// UnpackAccessControlUnauthorizedAccountError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error AccessControlUnauthorizedAccount(address account, bytes32 neededRole)
func (accessControl *AccessControl) UnpackAccessControlUnauthorizedAccountError(raw []byte) (*AccessControlAccessControlUnauthorizedAccount, error) {
	out := new(AccessControlAccessControlUnauthorizedAccount)
	if err := accessControl.abi.UnpackIntoInterface(out, "AccessControlUnauthorizedAccount", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// AccessControlECDSAInvalidSignature represents a ECDSAInvalidSignature error raised by the AccessControl contract.
type AccessControlECDSAInvalidSignature struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ECDSAInvalidSignature()
func AccessControlECDSAInvalidSignatureErrorID() common.Hash {
	return common.HexToHash("0xf645eedf0193584640b6b90cb9477e4c95b98636c148a891d4c0a146dc46e75a")
}

// UnpackECDSAInvalidSignatureError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ECDSAInvalidSignature()
func (accessControl *AccessControl) UnpackECDSAInvalidSignatureError(raw []byte) (*AccessControlECDSAInvalidSignature, error) {
	out := new(AccessControlECDSAInvalidSignature)
	if err := accessControl.abi.UnpackIntoInterface(out, "ECDSAInvalidSignature", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// AccessControlECDSAInvalidSignatureLength represents a ECDSAInvalidSignatureLength error raised by the AccessControl contract.
type AccessControlECDSAInvalidSignatureLength struct {
	Length *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ECDSAInvalidSignatureLength(uint256 length)
func AccessControlECDSAInvalidSignatureLengthErrorID() common.Hash {
	return common.HexToHash("0xfce698f7e8e5342cd615f641317bc45fe7e1e4a8b0a14dd1383ff8dc9c41917f")
}

// UnpackECDSAInvalidSignatureLengthError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ECDSAInvalidSignatureLength(uint256 length)
func (accessControl *AccessControl) UnpackECDSAInvalidSignatureLengthError(raw []byte) (*AccessControlECDSAInvalidSignatureLength, error) {
	out := new(AccessControlECDSAInvalidSignatureLength)
	if err := accessControl.abi.UnpackIntoInterface(out, "ECDSAInvalidSignatureLength", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// AccessControlECDSAInvalidSignatureS represents a ECDSAInvalidSignatureS error raised by the AccessControl contract.
type AccessControlECDSAInvalidSignatureS struct {
	S [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ECDSAInvalidSignatureS(bytes32 s)
func AccessControlECDSAInvalidSignatureSErrorID() common.Hash {
	return common.HexToHash("0xd78bce0cccb935155ed6428d1c13e50b7f3550fd2b66b9fe266006fea4a5e1eb")
}

// UnpackECDSAInvalidSignatureSError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ECDSAInvalidSignatureS(bytes32 s)
func (accessControl *AccessControl) UnpackECDSAInvalidSignatureSError(raw []byte) (*AccessControlECDSAInvalidSignatureS, error) {
	out := new(AccessControlECDSAInvalidSignatureS)
	if err := accessControl.abi.UnpackIntoInterface(out, "ECDSAInvalidSignatureS", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// AccessControlExpiredDeadline represents a ExpiredDeadline error raised by the AccessControl contract.
type AccessControlExpiredDeadline struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ExpiredDeadline()
func AccessControlExpiredDeadlineErrorID() common.Hash {
	return common.HexToHash("0xf87d92715f9f499ee1f1b5103829c3f258302333a0a10d428c7dc3a9097db9b1")
}

// UnpackExpiredDeadlineError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ExpiredDeadline()
func (accessControl *AccessControl) UnpackExpiredDeadlineError(raw []byte) (*AccessControlExpiredDeadline, error) {
	out := new(AccessControlExpiredDeadline)
	if err := accessControl.abi.UnpackIntoInterface(out, "ExpiredDeadline", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// AccessControlInvalidShortString represents a InvalidShortString error raised by the AccessControl contract.
type AccessControlInvalidShortString struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidShortString()
func AccessControlInvalidShortStringErrorID() common.Hash {
	return common.HexToHash("0xb3512b0c6163e5f0bafab72bb631b9d58cd7a731b082f910338aa21c83d5c274")
}

// UnpackInvalidShortStringError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidShortString()
func (accessControl *AccessControl) UnpackInvalidShortStringError(raw []byte) (*AccessControlInvalidShortString, error) {
	out := new(AccessControlInvalidShortString)
	if err := accessControl.abi.UnpackIntoInterface(out, "InvalidShortString", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// AccessControlStringTooLong represents a StringTooLong error raised by the AccessControl contract.
type AccessControlStringTooLong struct {
	Str string
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error StringTooLong(string str)
func AccessControlStringTooLongErrorID() common.Hash {
	return common.HexToHash("0x305a27a93f8e33b7392df0a0f91d6fc63847395853c45991eec52dbf24d72381")
}

// UnpackStringTooLongError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error StringTooLong(string str)
func (accessControl *AccessControl) UnpackStringTooLongError(raw []byte) (*AccessControlStringTooLong, error) {
	out := new(AccessControlStringTooLong)
	if err := accessControl.abi.UnpackIntoInterface(out, "StringTooLong", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// UnpackEvent unpacks event log based on topic0.
func (accessControl *AccessControl) UnpackEvent(log *types.Log) (interface {
	ContractEventName() string
	Topic0() common.Hash
}, error) {
	var mismatch = errors.New("event signature mismatch")
	if len(log.Topics) == 0 {
		return nil, mismatch
	}
	topic0 := log.Topics[0]
	if topic0 == accessControl.abi.Events["EIP712DomainChanged"].ID {
		return accessControl.UnpackEIP712DomainChangedEvent(log)
	}
	if topic0 == accessControl.abi.Events["RoleGranted"].ID {
		return accessControl.UnpackRoleGrantedEvent(log)
	}
	if topic0 == accessControl.abi.Events["RoleRevoked"].ID {
		return accessControl.UnpackRoleRevokedEvent(log)
	}
	return nil, mismatch
}

// AccessControlEIP712DomainChangedTopic0 returns the hash of the event signature.
//
// Solidity: event EIP712DomainChanged()
func AccessControlEIP712DomainChangedTopic0() common.Hash {
	return common.HexToHash("0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31")
}

// AccessControlRoleGrantedTopic0 returns the hash of the event signature.
//
// Solidity: event RoleGranted(bytes32 role, address account, address operator)
func AccessControlRoleGrantedTopic0() common.Hash {
	return common.HexToHash("0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d")
}

// AccessControlRoleRevokedTopic0 returns the hash of the event signature.
//
// Solidity: event RoleRevoked(bytes32 role, address account, address operator)
func AccessControlRoleRevokedTopic0() common.Hash {
	return common.HexToHash("0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b")
}

// GRANTOPERATIONMethodID returns the method ID for GRANT_OPERATION (0xfb06b36b).
//
// Solidity: function GRANT_OPERATION() view returns(bytes32)
func (accessControl *AccessControl) GRANTOPERATIONMethodID() [4]byte {
	return [4]byte{0xfb, 0x06, 0xb3, 0x6b}
}

// MANAGEROLEMethodID returns the method ID for MANAGE_ROLE (0x60a4b76a).
//
// Solidity: function MANAGE_ROLE() view returns(bytes32)
func (accessControl *AccessControl) MANAGEROLEMethodID() [4]byte {
	return [4]byte{0x60, 0xa4, 0xb7, 0x6a}
}

// REVOKEOPERATIONMethodID returns the method ID for REVOKE_OPERATION (0x8416e81d).
//
// Solidity: function REVOKE_OPERATION() view returns(bytes32)
func (accessControl *AccessControl) REVOKEOPERATIONMethodID() [4]byte {
	return [4]byte{0x84, 0x16, 0xe8, 0x1d}
}

// AccessControlEip712DomainMethodID returns the method ID for eip712Domain (0x84b0196e).
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (accessControl *AccessControl) AccessControlEip712DomainMethodID() [4]byte {
	return [4]byte{0x84, 0xb0, 0x19, 0x6e}
}

// GrantRoleMethodID returns the method ID for grantRole (0x2f2ff15d).
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (accessControl *AccessControl) GrantRoleMethodID() [4]byte {
	return [4]byte{0x2f, 0x2f, 0xf1, 0x5d}
}

// GrantRoleBySignatureMethodID returns the method ID for grantRoleBySignature (0xd61d2671).
//
// Solidity: function grantRoleBySignature(string roleString, address target, uint256 deadline, uint256 nonce, bytes signature, address signer) returns()
func (accessControl *AccessControl) GrantRoleBySignatureMethodID() [4]byte {
	return [4]byte{0xd6, 0x1d, 0x26, 0x71}
}

// HasRoleMethodID returns the method ID for hasRole (0x91d14854).
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (accessControl *AccessControl) HasRoleMethodID() [4]byte {
	return [4]byte{0x91, 0xd1, 0x48, 0x54}
}

// RevokeRoleMethodID returns the method ID for revokeRole (0xd547741f).
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (accessControl *AccessControl) RevokeRoleMethodID() [4]byte {
	return [4]byte{0xd5, 0x47, 0x74, 0x1f}
}

// RevokeRoleBySignatureMethodID returns the method ID for revokeRoleBySignature (0xe0f09f78).
//
// Solidity: function revokeRoleBySignature(string roleString, address target, uint256 deadline, uint256 nonce, bytes signature, address signer) returns()
func (accessControl *AccessControl) RevokeRoleBySignatureMethodID() [4]byte {
	return [4]byte{0xe0, 0xf0, 0x9f, 0x78}
}

// UnpackInputGRANTOPERATION unpacks the input data for the GRANT_OPERATION method.
//
// Solidity: function GRANT_OPERATION() view returns(bytes32)
func (accessControl *AccessControl) UnpackInputGRANTOPERATION(callData []byte) error {
	method, ok := accessControl.abi.Methods["GRANT_OPERATION"]
	if !ok {
		return errors.New("method 'GRANT_OPERATION' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputMANAGEROLE unpacks the input data for the MANAGE_ROLE method.
//
// Solidity: function MANAGE_ROLE() view returns(bytes32)
func (accessControl *AccessControl) UnpackInputMANAGEROLE(callData []byte) error {
	method, ok := accessControl.abi.Methods["MANAGE_ROLE"]
	if !ok {
		return errors.New("method 'MANAGE_ROLE' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputREVOKEOPERATION unpacks the input data for the REVOKE_OPERATION method.
//
// Solidity: function REVOKE_OPERATION() view returns(bytes32)
func (accessControl *AccessControl) UnpackInputREVOKEOPERATION(callData []byte) error {
	method, ok := accessControl.abi.Methods["REVOKE_OPERATION"]
	if !ok {
		return errors.New("method 'REVOKE_OPERATION' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputAccessControlEip712Domain unpacks the input data for the eip712Domain method.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (accessControl *AccessControl) UnpackInputAccessControlEip712Domain(callData []byte) error {
	method, ok := accessControl.abi.Methods["eip712Domain"]
	if !ok {
		return errors.New("method 'eip712Domain' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputGrantRole unpacks the input data for the grantRole method.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (accessControl *AccessControl) UnpackInputGrantRole(callData []byte) (role [32]byte, account common.Address, err error) {
	method, ok := accessControl.abi.Methods["grantRole"]
	if !ok {
		return [32]byte{}, common.Address{}, errors.New("method 'grantRole' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return [32]byte{}, common.Address{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return [32]byte{}, common.Address{}, err
	}
	role = *abi.ConvertType(arguments[0], new([32]byte)).(*[32]byte)
	account = *abi.ConvertType(arguments[1], new(common.Address)).(*common.Address)
	return role, account, nil
}

// UnpackInputGrantRoleBySignature unpacks the input data for the grantRoleBySignature method.
//
// Solidity: function grantRoleBySignature(string roleString, address target, uint256 deadline, uint256 nonce, bytes signature, address signer) returns()
func (accessControl *AccessControl) UnpackInputGrantRoleBySignature(callData []byte) (roleString string, target common.Address, deadline *big.Int, nonce *big.Int, signature []byte, signer common.Address, err error) {
	method, ok := accessControl.abi.Methods["grantRoleBySignature"]
	if !ok {
		return "", common.Address{}, nil, nil, nil, common.Address{}, errors.New("method 'grantRoleBySignature' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return "", common.Address{}, nil, nil, nil, common.Address{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return "", common.Address{}, nil, nil, nil, common.Address{}, err
	}
	roleString = *abi.ConvertType(arguments[0], new(string)).(*string)
	target = *abi.ConvertType(arguments[1], new(common.Address)).(*common.Address)
	deadline = abi.ConvertType(arguments[2], new(big.Int)).(*big.Int)
	nonce = abi.ConvertType(arguments[3], new(big.Int)).(*big.Int)
	signature = *abi.ConvertType(arguments[4], new([]byte)).(*[]byte)
	signer = *abi.ConvertType(arguments[5], new(common.Address)).(*common.Address)
	return roleString, target, deadline, nonce, signature, signer, nil
}

// UnpackInputHasRole unpacks the input data for the hasRole method.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (accessControl *AccessControl) UnpackInputHasRole(callData []byte) (role [32]byte, account common.Address, err error) {
	method, ok := accessControl.abi.Methods["hasRole"]
	if !ok {
		return [32]byte{}, common.Address{}, errors.New("method 'hasRole' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return [32]byte{}, common.Address{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return [32]byte{}, common.Address{}, err
	}
	role = *abi.ConvertType(arguments[0], new([32]byte)).(*[32]byte)
	account = *abi.ConvertType(arguments[1], new(common.Address)).(*common.Address)
	return role, account, nil
}

// UnpackInputRevokeRole unpacks the input data for the revokeRole method.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (accessControl *AccessControl) UnpackInputRevokeRole(callData []byte) (role [32]byte, account common.Address, err error) {
	method, ok := accessControl.abi.Methods["revokeRole"]
	if !ok {
		return [32]byte{}, common.Address{}, errors.New("method 'revokeRole' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return [32]byte{}, common.Address{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return [32]byte{}, common.Address{}, err
	}
	role = *abi.ConvertType(arguments[0], new([32]byte)).(*[32]byte)
	account = *abi.ConvertType(arguments[1], new(common.Address)).(*common.Address)
	return role, account, nil
}

// UnpackInputRevokeRoleBySignature unpacks the input data for the revokeRoleBySignature method.
//
// Solidity: function revokeRoleBySignature(string roleString, address target, uint256 deadline, uint256 nonce, bytes signature, address signer) returns()
func (accessControl *AccessControl) UnpackInputRevokeRoleBySignature(callData []byte) (roleString string, target common.Address, deadline *big.Int, nonce *big.Int, signature []byte, signer common.Address, err error) {
	method, ok := accessControl.abi.Methods["revokeRoleBySignature"]
	if !ok {
		return "", common.Address{}, nil, nil, nil, common.Address{}, errors.New("method 'revokeRoleBySignature' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return "", common.Address{}, nil, nil, nil, common.Address{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return "", common.Address{}, nil, nil, nil, common.Address{}, err
	}
	roleString = *abi.ConvertType(arguments[0], new(string)).(*string)
	target = *abi.ConvertType(arguments[1], new(common.Address)).(*common.Address)
	deadline = abi.ConvertType(arguments[2], new(big.Int)).(*big.Int)
	nonce = abi.ConvertType(arguments[3], new(big.Int)).(*big.Int)
	signature = *abi.ConvertType(arguments[4], new([]byte)).(*[]byte)
	signer = *abi.ConvertType(arguments[5], new(common.Address)).(*common.Address)
	return roleString, target, deadline, nonce, signature, signer, nil
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event EIP712DomainChanged()
func (AccessControlEIP712DomainChanged) Topic0() common.Hash {
	return common.HexToHash("0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event RoleGranted(bytes32 role, address account, address operator)
func (AccessControlRoleGranted) Topic0() common.Hash {
	return common.HexToHash("0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event RoleRevoked(bytes32 role, address account, address operator)
func (AccessControlRoleRevoked) Topic0() common.Hash {
	return common.HexToHash("0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b")
}