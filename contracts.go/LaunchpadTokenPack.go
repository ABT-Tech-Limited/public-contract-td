// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contractpack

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

// LaunchpadTokenMetaData contains all meta data concerning the LaunchpadToken contract.
var LaunchpadTokenMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name_\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol_\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"decimals_\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"maxSupply_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"initialSupply_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenOwner\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"metadata_\",\"type\":\"string\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"expectedSigner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"actualSigner\",\"type\":\"address\"}],\"name\":\"AccessControlInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ECDSAInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"ECDSAInvalidSignatureLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"ECDSAInvalidSignatureS\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"increasedSupply\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"cap\",\"type\":\"uint256\"}],\"name\":\"ERC20ExceededCap\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ERC20FrozenAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"cap\",\"type\":\"uint256\"}],\"name\":\"ERC20InvalidCap\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"ERC2612ExpiredSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC2612InvalidSigner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"provided\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAllowed\",\"type\":\"uint256\"}],\"name\":\"ExceedsMaximum\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpiredDeadline\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"currentNonce\",\"type\":\"uint256\"}],\"name\":\"InvalidAccountNonce\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"decimals\",\"type\":\"uint8\"}],\"name\":\"InvalidDecimals\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"usedNonce\",\"type\":\"uint256\"}],\"name\":\"InvalidNonce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRecipientAndAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidShortString\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"str\",\"type\":\"string\"}],\"name\":\"StringTooLong\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"freezer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"account\",\"type\":\"address[]\"}],\"name\":\"AccountFrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"unfreezer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"account\",\"type\":\"address[]\"}],\"name\":\"AccountUnfrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"metadata\",\"type\":\"string\"}],\"name\":\"Metadata\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"GRANT_OPERATION\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MANAGE_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MINT_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"REVOKE_OPERATION\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"toList\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountList\",\"type\":\"uint256[]\"}],\"name\":\"batchTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"freezeAccount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"roleString\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"grantRoleBySignature\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"isFrozen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"metadata\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"roleString\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"revokeRoleBySignature\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"metadata_\",\"type\":\"string\"}],\"name\":\"setMetadata\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"unfreezeAccount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "LaunchpadToken",
}

// LaunchpadToken is an auto generated Go binding around an Ethereum contract.
type LaunchpadToken struct {
	abi abi.ABI
}

// NewLaunchpadToken creates a new instance of LaunchpadToken.
func NewLaunchpadToken() *LaunchpadToken {
	parsed, err := LaunchpadTokenMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &LaunchpadToken{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *LaunchpadToken) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(string name_, string symbol_, uint8 decimals_, uint256 maxSupply_, uint256 initialSupply_, address tokenOwner, string metadata_) returns()
func (launchpadToken *LaunchpadToken) PackConstructor(name_ string, symbol_ string, decimals_ uint8, maxSupply_ *big.Int, initialSupply_ *big.Int, tokenOwner common.Address, metadata_ string) []byte {
	enc, err := launchpadToken.abi.Pack("", name_, symbol_, decimals_, maxSupply_, initialSupply_, tokenOwner, metadata_)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDOMAINSEPARATOR is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (launchpadToken *LaunchpadToken) PackDOMAINSEPARATOR() []byte {
	enc, err := launchpadToken.abi.Pack("DOMAIN_SEPARATOR")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackDOMAINSEPARATOR is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (launchpadToken *LaunchpadToken) UnpackDOMAINSEPARATOR(data []byte) ([32]byte, error) {
	out, err := launchpadToken.abi.Unpack("DOMAIN_SEPARATOR", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, err
}

// PackGRANTOPERATION is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfb06b36b.
//
// Solidity: function GRANT_OPERATION() view returns(bytes32)
func (launchpadToken *LaunchpadToken) PackGRANTOPERATION() []byte {
	enc, err := launchpadToken.abi.Pack("GRANT_OPERATION")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackGRANTOPERATION is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfb06b36b.
//
// Solidity: function GRANT_OPERATION() view returns(bytes32)
func (launchpadToken *LaunchpadToken) UnpackGRANTOPERATION(data []byte) ([32]byte, error) {
	out, err := launchpadToken.abi.Unpack("GRANT_OPERATION", data)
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
func (launchpadToken *LaunchpadToken) PackMANAGEROLE() []byte {
	enc, err := launchpadToken.abi.Pack("MANAGE_ROLE")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackMANAGEROLE is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x60a4b76a.
//
// Solidity: function MANAGE_ROLE() view returns(bytes32)
func (launchpadToken *LaunchpadToken) UnpackMANAGEROLE(data []byte) ([32]byte, error) {
	out, err := launchpadToken.abi.Unpack("MANAGE_ROLE", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, err
}

// PackMINTROLE is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe9a9c850.
//
// Solidity: function MINT_ROLE() view returns(bytes32)
func (launchpadToken *LaunchpadToken) PackMINTROLE() []byte {
	enc, err := launchpadToken.abi.Pack("MINT_ROLE")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackMINTROLE is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe9a9c850.
//
// Solidity: function MINT_ROLE() view returns(bytes32)
func (launchpadToken *LaunchpadToken) UnpackMINTROLE(data []byte) ([32]byte, error) {
	out, err := launchpadToken.abi.Unpack("MINT_ROLE", data)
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
func (launchpadToken *LaunchpadToken) PackREVOKEOPERATION() []byte {
	enc, err := launchpadToken.abi.Pack("REVOKE_OPERATION")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackREVOKEOPERATION is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8416e81d.
//
// Solidity: function REVOKE_OPERATION() view returns(bytes32)
func (launchpadToken *LaunchpadToken) UnpackREVOKEOPERATION(data []byte) ([32]byte, error) {
	out, err := launchpadToken.abi.Unpack("REVOKE_OPERATION", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, err
}

// PackAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (launchpadToken *LaunchpadToken) PackAllowance(owner common.Address, spender common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("allowance", owner, spender)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackAllowance(data []byte) (*big.Int, error) {
	out, err := launchpadToken.abi.Unpack("allowance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackApprove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (launchpadToken *LaunchpadToken) PackApprove(spender common.Address, value *big.Int) []byte {
	enc, err := launchpadToken.abi.Pack("approve", spender, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackApprove is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (launchpadToken *LaunchpadToken) UnpackApprove(data []byte) (bool, error) {
	out, err := launchpadToken.abi.Unpack("approve", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, err
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (launchpadToken *LaunchpadToken) PackBalanceOf(account common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("balanceOf", account)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := launchpadToken.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackBatchTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x88d695b2.
//
// Solidity: function batchTransfer(address[] toList, uint256[] amountList) returns()
func (launchpadToken *LaunchpadToken) PackBatchTransfer(toList []common.Address, amountList []*big.Int) []byte {
	enc, err := launchpadToken.abi.Pack("batchTransfer", toList, amountList)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBurn is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (launchpadToken *LaunchpadToken) PackBurn(amount *big.Int) []byte {
	enc, err := launchpadToken.abi.Pack("burn", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackCap is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x355274ea.
//
// Solidity: function cap() view returns(uint256)
func (launchpadToken *LaunchpadToken) PackCap() []byte {
	enc, err := launchpadToken.abi.Pack("cap")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackCap is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x355274ea.
//
// Solidity: function cap() view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackCap(data []byte) (*big.Int, error) {
	out, err := launchpadToken.abi.Unpack("cap", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackDecimals is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (launchpadToken *LaunchpadToken) PackDecimals() []byte {
	enc, err := launchpadToken.abi.Pack("decimals")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackDecimals is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (launchpadToken *LaunchpadToken) UnpackDecimals(data []byte) (uint8, error) {
	out, err := launchpadToken.abi.Unpack("decimals", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, err
}

// PackLaunchpadTokenEip712Domain is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (launchpadToken *LaunchpadToken) PackLaunchpadTokenEip712Domain() []byte {
	enc, err := launchpadToken.abi.Pack("eip712Domain")
	if err != nil {
		panic(err)
	}
	return enc
}

// LaunchpadTokenEip712DomainOutput serves as a container for the return parameters of contract
// method LaunchpadTokenEip712Domain.
type LaunchpadTokenEip712DomainOutput struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}

// UnpackLaunchpadTokenEip712Domain is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (launchpadToken *LaunchpadToken) UnpackLaunchpadTokenEip712Domain(data []byte) (LaunchpadTokenEip712DomainOutput, error) {
	out, err := launchpadToken.abi.Unpack("eip712Domain", data)
	outstruct := new(LaunchpadTokenEip712DomainOutput)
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

// PackFreezeAccount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x536d2277.
//
// Solidity: function freezeAccount(address[] addresses) returns()
func (launchpadToken *LaunchpadToken) PackFreezeAccount(addresses []common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("freezeAccount", addresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGrantRole is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (launchpadToken *LaunchpadToken) PackGrantRole(role [32]byte, account common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("grantRole", role, account)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGrantRoleBySignature is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd61d2671.
//
// Solidity: function grantRoleBySignature(string roleString, address target, uint256 deadline, uint256 nonce, bytes signature, address signer) returns()
func (launchpadToken *LaunchpadToken) PackGrantRoleBySignature(roleString string, target common.Address, deadline *big.Int, nonce *big.Int, signature []byte, signer common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("grantRoleBySignature", roleString, target, deadline, nonce, signature, signer)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackHasRole is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (launchpadToken *LaunchpadToken) PackHasRole(role [32]byte, account common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("hasRole", role, account)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackHasRole is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (launchpadToken *LaunchpadToken) UnpackHasRole(data []byte) (bool, error) {
	out, err := launchpadToken.abi.Unpack("hasRole", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, err
}

// PackInitialSupply is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x378dc3dc.
//
// Solidity: function initialSupply() view returns(uint256)
func (launchpadToken *LaunchpadToken) PackInitialSupply() []byte {
	enc, err := launchpadToken.abi.Pack("initialSupply")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackInitialSupply is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x378dc3dc.
//
// Solidity: function initialSupply() view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackInitialSupply(data []byte) (*big.Int, error) {
	out, err := launchpadToken.abi.Unpack("initialSupply", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackIsFrozen is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe5839836.
//
// Solidity: function isFrozen(address account) view returns(bool)
func (launchpadToken *LaunchpadToken) PackIsFrozen(account common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("isFrozen", account)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackIsFrozen is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe5839836.
//
// Solidity: function isFrozen(address account) view returns(bool)
func (launchpadToken *LaunchpadToken) UnpackIsFrozen(data []byte) (bool, error) {
	out, err := launchpadToken.abi.Unpack("isFrozen", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, err
}

// PackMetadata is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x392f37e9.
//
// Solidity: function metadata() view returns(string)
func (launchpadToken *LaunchpadToken) PackMetadata() []byte {
	enc, err := launchpadToken.abi.Pack("metadata")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackMetadata is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x392f37e9.
//
// Solidity: function metadata() view returns(string)
func (launchpadToken *LaunchpadToken) UnpackMetadata(data []byte) (string, error) {
	out, err := launchpadToken.abi.Unpack("metadata", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, err
}

// PackMint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40c10f19.
//
// Solidity: function mint(address to, uint256 amount) returns()
func (launchpadToken *LaunchpadToken) PackMint(to common.Address, amount *big.Int) []byte {
	enc, err := launchpadToken.abi.Pack("mint", to, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackMulticall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (launchpadToken *LaunchpadToken) PackMulticall(data [][]byte) []byte {
	enc, err := launchpadToken.abi.Pack("multicall", data)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackMulticall is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (launchpadToken *LaunchpadToken) UnpackMulticall(data []byte) ([][]byte, error) {
	out, err := launchpadToken.abi.Unpack("multicall", data)
	if err != nil {
		return *new([][]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([][]byte)).(*[][]byte)
	return out0, err
}

// PackName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (launchpadToken *LaunchpadToken) PackName() []byte {
	enc, err := launchpadToken.abi.Pack("name")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackName is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (launchpadToken *LaunchpadToken) UnpackName(data []byte) (string, error) {
	out, err := launchpadToken.abi.Unpack("name", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, err
}

// PackNonces is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x502e1a16.
//
// Solidity: function nonces(address , uint256 ) view returns(bool)
func (launchpadToken *LaunchpadToken) PackNonces(arg0 common.Address, arg1 *big.Int) []byte {
	enc, err := launchpadToken.abi.Pack("nonces", arg0, arg1)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackNonces is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x502e1a16.
//
// Solidity: function nonces(address , uint256 ) view returns(bool)
func (launchpadToken *LaunchpadToken) UnpackNonces(data []byte) (bool, error) {
	out, err := launchpadToken.abi.Unpack("nonces", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, err
}

// PackNonces0 is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (launchpadToken *LaunchpadToken) PackNonces0(owner common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("nonces0", owner)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackNonces0 is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackNonces0(data []byte) (*big.Int, error) {
	out, err := launchpadToken.abi.Unpack("nonces0", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (launchpadToken *LaunchpadToken) PackOwner() []byte {
	enc, err := launchpadToken.abi.Pack("owner")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (launchpadToken *LaunchpadToken) UnpackOwner(data []byte) (common.Address, error) {
	out, err := launchpadToken.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, err
}

// PackPause is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8456cb59.
//
// Solidity: function pause() returns()
func (launchpadToken *LaunchpadToken) PackPause() []byte {
	enc, err := launchpadToken.abi.Pack("pause")
	if err != nil {
		panic(err)
	}
	return enc
}

// PackPaused is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (launchpadToken *LaunchpadToken) PackPaused() []byte {
	enc, err := launchpadToken.abi.Pack("paused")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackPaused is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (launchpadToken *LaunchpadToken) UnpackPaused(data []byte) (bool, error) {
	out, err := launchpadToken.abi.Unpack("paused", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, err
}

// PackPermit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (launchpadToken *LaunchpadToken) PackPermit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) []byte {
	enc, err := launchpadToken.abi.Pack("permit", owner, spender, value, deadline, v, r, s)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackRenounceOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (launchpadToken *LaunchpadToken) PackRenounceOwnership() []byte {
	enc, err := launchpadToken.abi.Pack("renounceOwnership")
	if err != nil {
		panic(err)
	}
	return enc
}

// PackRevokeRole is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (launchpadToken *LaunchpadToken) PackRevokeRole(role [32]byte, account common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("revokeRole", role, account)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackRevokeRoleBySignature is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe0f09f78.
//
// Solidity: function revokeRoleBySignature(string roleString, address target, uint256 deadline, uint256 nonce, bytes signature, address signer) returns()
func (launchpadToken *LaunchpadToken) PackRevokeRoleBySignature(roleString string, target common.Address, deadline *big.Int, nonce *big.Int, signature []byte, signer common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("revokeRoleBySignature", roleString, target, deadline, nonce, signature, signer)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackSetMetadata is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa49a1e7d.
//
// Solidity: function setMetadata(string metadata_) returns()
func (launchpadToken *LaunchpadToken) PackSetMetadata(metadata string) []byte {
	enc, err := launchpadToken.abi.Pack("setMetadata", metadata)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackSymbol is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (launchpadToken *LaunchpadToken) PackSymbol() []byte {
	enc, err := launchpadToken.abi.Pack("symbol")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackSymbol is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (launchpadToken *LaunchpadToken) UnpackSymbol(data []byte) (string, error) {
	out, err := launchpadToken.abi.Unpack("symbol", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, err
}

// PackTotalSupply is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (launchpadToken *LaunchpadToken) PackTotalSupply() []byte {
	enc, err := launchpadToken.abi.Pack("totalSupply")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackTotalSupply is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackTotalSupply(data []byte) (*big.Int, error) {
	out, err := launchpadToken.abi.Unpack("totalSupply", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (launchpadToken *LaunchpadToken) PackTransfer(to common.Address, amount *big.Int) []byte {
	enc, err := launchpadToken.abi.Pack("transfer", to, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackTransfer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (launchpadToken *LaunchpadToken) UnpackTransfer(data []byte) (bool, error) {
	out, err := launchpadToken.abi.Unpack("transfer", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, err
}

// PackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (launchpadToken *LaunchpadToken) PackTransferFrom(from common.Address, to common.Address, amount *big.Int) []byte {
	enc, err := launchpadToken.abi.Pack("transferFrom", from, to, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackTransferFrom is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (launchpadToken *LaunchpadToken) UnpackTransferFrom(data []byte) (bool, error) {
	out, err := launchpadToken.abi.Unpack("transferFrom", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, err
}

// PackTransferOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (launchpadToken *LaunchpadToken) PackTransferOwnership(newOwner common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("transferOwnership", newOwner)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackUnfreezeAccount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd080c58.
//
// Solidity: function unfreezeAccount(address[] addresses) returns()
func (launchpadToken *LaunchpadToken) PackUnfreezeAccount(addresses []common.Address) []byte {
	enc, err := launchpadToken.abi.Pack("unfreezeAccount", addresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackUnpause is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (launchpadToken *LaunchpadToken) PackUnpause() []byte {
	enc, err := launchpadToken.abi.Pack("unpause")
	if err != nil {
		panic(err)
	}
	return enc
}

// LaunchpadTokenAccountFrozen represents a AccountFrozen event raised by the LaunchpadToken contract.
type LaunchpadTokenAccountFrozen struct {
	Freezer common.Address
	Account []common.Address
	Raw     *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenAccountFrozenEventName = "AccountFrozen"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenAccountFrozen) ContractEventName() string {
	return LaunchpadTokenAccountFrozenEventName
}

// UnpackAccountFrozenEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event AccountFrozen(address indexed freezer, address[] account)
func (launchpadToken *LaunchpadToken) UnpackAccountFrozenEvent(log *types.Log) (*LaunchpadTokenAccountFrozen, error) {
	event := "AccountFrozen"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenAccountFrozen)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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

// LaunchpadTokenAccountUnfrozen represents a AccountUnfrozen event raised by the LaunchpadToken contract.
type LaunchpadTokenAccountUnfrozen struct {
	Unfreezer common.Address
	Account   []common.Address
	Raw       *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenAccountUnfrozenEventName = "AccountUnfrozen"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenAccountUnfrozen) ContractEventName() string {
	return LaunchpadTokenAccountUnfrozenEventName
}

// UnpackAccountUnfrozenEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event AccountUnfrozen(address indexed unfreezer, address[] account)
func (launchpadToken *LaunchpadToken) UnpackAccountUnfrozenEvent(log *types.Log) (*LaunchpadTokenAccountUnfrozen, error) {
	event := "AccountUnfrozen"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenAccountUnfrozen)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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

// LaunchpadTokenApproval represents a Approval event raised by the LaunchpadToken contract.
type LaunchpadTokenApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenApprovalEventName = "Approval"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenApproval) ContractEventName() string {
	return LaunchpadTokenApprovalEventName
}

// UnpackApprovalEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (launchpadToken *LaunchpadToken) UnpackApprovalEvent(log *types.Log) (*LaunchpadTokenApproval, error) {
	event := "Approval"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenApproval)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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

// LaunchpadTokenEIP712DomainChanged represents a EIP712DomainChanged event raised by the LaunchpadToken contract.
type LaunchpadTokenEIP712DomainChanged struct {
	Raw *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenEIP712DomainChangedEventName = "EIP712DomainChanged"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenEIP712DomainChanged) ContractEventName() string {
	return LaunchpadTokenEIP712DomainChangedEventName
}

// UnpackEIP712DomainChangedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EIP712DomainChanged()
func (launchpadToken *LaunchpadToken) UnpackEIP712DomainChangedEvent(log *types.Log) (*LaunchpadTokenEIP712DomainChanged, error) {
	event := "EIP712DomainChanged"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenEIP712DomainChanged)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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

// LaunchpadTokenMetadata represents a Metadata event raised by the LaunchpadToken contract.
type LaunchpadTokenMetadata struct {
	Metadata string
	Raw      *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenMetadataEventName = "Metadata"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenMetadata) ContractEventName() string {
	return LaunchpadTokenMetadataEventName
}

// UnpackMetadataEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Metadata(string metadata)
func (launchpadToken *LaunchpadToken) UnpackMetadataEvent(log *types.Log) (*LaunchpadTokenMetadata, error) {
	event := "Metadata"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenMetadata)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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

// LaunchpadTokenOwnershipTransferred represents a OwnershipTransferred event raised by the LaunchpadToken contract.
type LaunchpadTokenOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenOwnershipTransferredEventName = "OwnershipTransferred"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenOwnershipTransferred) ContractEventName() string {
	return LaunchpadTokenOwnershipTransferredEventName
}

// UnpackOwnershipTransferredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (launchpadToken *LaunchpadToken) UnpackOwnershipTransferredEvent(log *types.Log) (*LaunchpadTokenOwnershipTransferred, error) {
	event := "OwnershipTransferred"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenOwnershipTransferred)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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

// LaunchpadTokenPaused represents a Paused event raised by the LaunchpadToken contract.
type LaunchpadTokenPaused struct {
	Account common.Address
	Raw     *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenPausedEventName = "Paused"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenPaused) ContractEventName() string {
	return LaunchpadTokenPausedEventName
}

// UnpackPausedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Paused(address account)
func (launchpadToken *LaunchpadToken) UnpackPausedEvent(log *types.Log) (*LaunchpadTokenPaused, error) {
	event := "Paused"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenPaused)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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

// LaunchpadTokenRoleGranted represents a RoleGranted event raised by the LaunchpadToken contract.
type LaunchpadTokenRoleGranted struct {
	Role     [32]byte
	Account  common.Address
	Operator common.Address
	Raw      *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenRoleGrantedEventName = "RoleGranted"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenRoleGranted) ContractEventName() string {
	return LaunchpadTokenRoleGrantedEventName
}

// UnpackRoleGrantedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed operator)
func (launchpadToken *LaunchpadToken) UnpackRoleGrantedEvent(log *types.Log) (*LaunchpadTokenRoleGranted, error) {
	event := "RoleGranted"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenRoleGranted)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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

// LaunchpadTokenRoleRevoked represents a RoleRevoked event raised by the LaunchpadToken contract.
type LaunchpadTokenRoleRevoked struct {
	Role     [32]byte
	Account  common.Address
	Operator common.Address
	Raw      *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenRoleRevokedEventName = "RoleRevoked"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenRoleRevoked) ContractEventName() string {
	return LaunchpadTokenRoleRevokedEventName
}

// UnpackRoleRevokedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed operator)
func (launchpadToken *LaunchpadToken) UnpackRoleRevokedEvent(log *types.Log) (*LaunchpadTokenRoleRevoked, error) {
	event := "RoleRevoked"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenRoleRevoked)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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

// LaunchpadTokenTransfer represents a Transfer event raised by the LaunchpadToken contract.
type LaunchpadTokenTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenTransferEventName = "Transfer"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenTransfer) ContractEventName() string {
	return LaunchpadTokenTransferEventName
}

// UnpackTransferEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (launchpadToken *LaunchpadToken) UnpackTransferEvent(log *types.Log) (*LaunchpadTokenTransfer, error) {
	event := "Transfer"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenTransfer)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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

// LaunchpadTokenUnpaused represents a Unpaused event raised by the LaunchpadToken contract.
type LaunchpadTokenUnpaused struct {
	Account common.Address
	Raw     *types.Log // Blockchain specific contextual infos
}

const LaunchpadTokenUnpausedEventName = "Unpaused"

// ContractEventName returns the user-defined event name.
func (LaunchpadTokenUnpaused) ContractEventName() string {
	return LaunchpadTokenUnpausedEventName
}

// UnpackUnpausedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Unpaused(address account)
func (launchpadToken *LaunchpadToken) UnpackUnpausedEvent(log *types.Log) (*LaunchpadTokenUnpaused, error) {
	event := "Unpaused"
	if log.Topics[0] != launchpadToken.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(LaunchpadTokenUnpaused)
	if len(log.Data) > 0 {
		if err := launchpadToken.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range launchpadToken.abi.Events[event].Inputs {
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
func (launchpadToken *LaunchpadToken) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["AccessControlInvalidSignature"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackAccessControlInvalidSignatureError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["AccessControlUnauthorizedAccount"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackAccessControlUnauthorizedAccountError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["AddressEmptyCode"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackAddressEmptyCodeError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ECDSAInvalidSignature"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackECDSAInvalidSignatureError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ECDSAInvalidSignatureLength"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackECDSAInvalidSignatureLengthError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ECDSAInvalidSignatureS"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackECDSAInvalidSignatureSError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC20ExceededCap"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC20ExceededCapError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC20FrozenAccount"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC20FrozenAccountError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC20InsufficientAllowance"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC20InsufficientAllowanceError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC20InsufficientBalance"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC20InsufficientBalanceError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC20InvalidApprover"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC20InvalidApproverError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC20InvalidCap"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC20InvalidCapError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC20InvalidReceiver"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC20InvalidReceiverError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC20InvalidSender"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC20InvalidSenderError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC20InvalidSpender"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC20InvalidSpenderError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC2612ExpiredSignature"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC2612ExpiredSignatureError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ERC2612InvalidSigner"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackERC2612InvalidSignerError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["EnforcedPause"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackEnforcedPauseError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ExceedsMaximum"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackExceedsMaximumError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ExpectedPause"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackExpectedPauseError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["ExpiredDeadline"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackExpiredDeadlineError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["FailedCall"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackFailedCallError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["InvalidAccountNonce"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackInvalidAccountNonceError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["InvalidDecimals"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackInvalidDecimalsError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["InvalidNonce"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackInvalidNonceError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["InvalidRecipientAndAmount"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackInvalidRecipientAndAmountError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["InvalidShortString"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackInvalidShortStringError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["OwnableInvalidOwner"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackOwnableInvalidOwnerError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["OwnableUnauthorizedAccount"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackOwnableUnauthorizedAccountError(raw[4:])
	}
	if bytes.Equal(raw[:4], launchpadToken.abi.Errors["StringTooLong"].ID.Bytes()[:4]) {
		return launchpadToken.UnpackStringTooLongError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// LaunchpadTokenAccessControlInvalidSignature represents a AccessControlInvalidSignature error raised by the LaunchpadToken contract.
type LaunchpadTokenAccessControlInvalidSignature struct {
	ExpectedSigner common.Address
	ActualSigner   common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error AccessControlInvalidSignature(address expectedSigner, address actualSigner)
func LaunchpadTokenAccessControlInvalidSignatureErrorID() common.Hash {
	return common.HexToHash("0x3a145c3e3b7493d114e5f20170f8b28126d98d0da5d67c9f8f15bb71ce7752c9")
}

// UnpackAccessControlInvalidSignatureError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error AccessControlInvalidSignature(address expectedSigner, address actualSigner)
func (launchpadToken *LaunchpadToken) UnpackAccessControlInvalidSignatureError(raw []byte) (*LaunchpadTokenAccessControlInvalidSignature, error) {
	out := new(LaunchpadTokenAccessControlInvalidSignature)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "AccessControlInvalidSignature", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenAccessControlUnauthorizedAccount represents a AccessControlUnauthorizedAccount error raised by the LaunchpadToken contract.
type LaunchpadTokenAccessControlUnauthorizedAccount struct {
	Account    common.Address
	NeededRole [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error AccessControlUnauthorizedAccount(address account, bytes32 neededRole)
func LaunchpadTokenAccessControlUnauthorizedAccountErrorID() common.Hash {
	return common.HexToHash("0xe2517d3fbfae6f8515ef5ff1ccedc3933ab0cbbda0b492c06eb54ad10ef03b3e")
}

// UnpackAccessControlUnauthorizedAccountError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error AccessControlUnauthorizedAccount(address account, bytes32 neededRole)
func (launchpadToken *LaunchpadToken) UnpackAccessControlUnauthorizedAccountError(raw []byte) (*LaunchpadTokenAccessControlUnauthorizedAccount, error) {
	out := new(LaunchpadTokenAccessControlUnauthorizedAccount)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "AccessControlUnauthorizedAccount", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenAddressEmptyCode represents a AddressEmptyCode error raised by the LaunchpadToken contract.
type LaunchpadTokenAddressEmptyCode struct {
	Target common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error AddressEmptyCode(address target)
func LaunchpadTokenAddressEmptyCodeErrorID() common.Hash {
	return common.HexToHash("0x9996b315c842ff135b8fc4a08ad5df1c344efbc03d2687aecc0678050d2aac89")
}

// UnpackAddressEmptyCodeError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error AddressEmptyCode(address target)
func (launchpadToken *LaunchpadToken) UnpackAddressEmptyCodeError(raw []byte) (*LaunchpadTokenAddressEmptyCode, error) {
	out := new(LaunchpadTokenAddressEmptyCode)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "AddressEmptyCode", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenECDSAInvalidSignature represents a ECDSAInvalidSignature error raised by the LaunchpadToken contract.
type LaunchpadTokenECDSAInvalidSignature struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ECDSAInvalidSignature()
func LaunchpadTokenECDSAInvalidSignatureErrorID() common.Hash {
	return common.HexToHash("0xf645eedf0193584640b6b90cb9477e4c95b98636c148a891d4c0a146dc46e75a")
}

// UnpackECDSAInvalidSignatureError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ECDSAInvalidSignature()
func (launchpadToken *LaunchpadToken) UnpackECDSAInvalidSignatureError(raw []byte) (*LaunchpadTokenECDSAInvalidSignature, error) {
	out := new(LaunchpadTokenECDSAInvalidSignature)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ECDSAInvalidSignature", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenECDSAInvalidSignatureLength represents a ECDSAInvalidSignatureLength error raised by the LaunchpadToken contract.
type LaunchpadTokenECDSAInvalidSignatureLength struct {
	Length *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ECDSAInvalidSignatureLength(uint256 length)
func LaunchpadTokenECDSAInvalidSignatureLengthErrorID() common.Hash {
	return common.HexToHash("0xfce698f7e8e5342cd615f641317bc45fe7e1e4a8b0a14dd1383ff8dc9c41917f")
}

// UnpackECDSAInvalidSignatureLengthError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ECDSAInvalidSignatureLength(uint256 length)
func (launchpadToken *LaunchpadToken) UnpackECDSAInvalidSignatureLengthError(raw []byte) (*LaunchpadTokenECDSAInvalidSignatureLength, error) {
	out := new(LaunchpadTokenECDSAInvalidSignatureLength)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ECDSAInvalidSignatureLength", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenECDSAInvalidSignatureS represents a ECDSAInvalidSignatureS error raised by the LaunchpadToken contract.
type LaunchpadTokenECDSAInvalidSignatureS struct {
	S [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ECDSAInvalidSignatureS(bytes32 s)
func LaunchpadTokenECDSAInvalidSignatureSErrorID() common.Hash {
	return common.HexToHash("0xd78bce0cccb935155ed6428d1c13e50b7f3550fd2b66b9fe266006fea4a5e1eb")
}

// UnpackECDSAInvalidSignatureSError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ECDSAInvalidSignatureS(bytes32 s)
func (launchpadToken *LaunchpadToken) UnpackECDSAInvalidSignatureSError(raw []byte) (*LaunchpadTokenECDSAInvalidSignatureS, error) {
	out := new(LaunchpadTokenECDSAInvalidSignatureS)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ECDSAInvalidSignatureS", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC20ExceededCap represents a ERC20ExceededCap error raised by the LaunchpadToken contract.
type LaunchpadTokenERC20ExceededCap struct {
	IncreasedSupply *big.Int
	Cap             *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20ExceededCap(uint256 increasedSupply, uint256 cap)
func LaunchpadTokenERC20ExceededCapErrorID() common.Hash {
	return common.HexToHash("0x9e79f854e7e443a7e81774a004f97452fde67fc40f1ae7a0ecb8c360c4f564ac")
}

// UnpackERC20ExceededCapError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20ExceededCap(uint256 increasedSupply, uint256 cap)
func (launchpadToken *LaunchpadToken) UnpackERC20ExceededCapError(raw []byte) (*LaunchpadTokenERC20ExceededCap, error) {
	out := new(LaunchpadTokenERC20ExceededCap)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC20ExceededCap", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC20FrozenAccount represents a ERC20FrozenAccount error raised by the LaunchpadToken contract.
type LaunchpadTokenERC20FrozenAccount struct {
	Account common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20FrozenAccount(address account)
func LaunchpadTokenERC20FrozenAccountErrorID() common.Hash {
	return common.HexToHash("0x74e07e55896544e44b6a147911a147147ed8bd53e4e2aa78f245d2657878f755")
}

// UnpackERC20FrozenAccountError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20FrozenAccount(address account)
func (launchpadToken *LaunchpadToken) UnpackERC20FrozenAccountError(raw []byte) (*LaunchpadTokenERC20FrozenAccount, error) {
	out := new(LaunchpadTokenERC20FrozenAccount)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC20FrozenAccount", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC20InsufficientAllowance represents a ERC20InsufficientAllowance error raised by the LaunchpadToken contract.
type LaunchpadTokenERC20InsufficientAllowance struct {
	Spender   common.Address
	Allowance *big.Int
	Needed    *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InsufficientAllowance(address spender, uint256 allowance, uint256 needed)
func LaunchpadTokenERC20InsufficientAllowanceErrorID() common.Hash {
	return common.HexToHash("0xfb8f41b23e99d2101d86da76cdfa87dd51c82ed07d3cb62cbc473e469dbc75c3")
}

// UnpackERC20InsufficientAllowanceError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InsufficientAllowance(address spender, uint256 allowance, uint256 needed)
func (launchpadToken *LaunchpadToken) UnpackERC20InsufficientAllowanceError(raw []byte) (*LaunchpadTokenERC20InsufficientAllowance, error) {
	out := new(LaunchpadTokenERC20InsufficientAllowance)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC20InsufficientAllowance", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC20InsufficientBalance represents a ERC20InsufficientBalance error raised by the LaunchpadToken contract.
type LaunchpadTokenERC20InsufficientBalance struct {
	Sender  common.Address
	Balance *big.Int
	Needed  *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InsufficientBalance(address sender, uint256 balance, uint256 needed)
func LaunchpadTokenERC20InsufficientBalanceErrorID() common.Hash {
	return common.HexToHash("0xe450d38cd8d9f7d95077d567d60ed49c7254716e6ad08fc9872816c97e0ffec6")
}

// UnpackERC20InsufficientBalanceError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InsufficientBalance(address sender, uint256 balance, uint256 needed)
func (launchpadToken *LaunchpadToken) UnpackERC20InsufficientBalanceError(raw []byte) (*LaunchpadTokenERC20InsufficientBalance, error) {
	out := new(LaunchpadTokenERC20InsufficientBalance)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC20InsufficientBalance", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC20InvalidApprover represents a ERC20InvalidApprover error raised by the LaunchpadToken contract.
type LaunchpadTokenERC20InvalidApprover struct {
	Approver common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InvalidApprover(address approver)
func LaunchpadTokenERC20InvalidApproverErrorID() common.Hash {
	return common.HexToHash("0xe602df05cc75712490294c6c104ab7c17f4030363910a7a2626411c6d3118847")
}

// UnpackERC20InvalidApproverError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InvalidApprover(address approver)
func (launchpadToken *LaunchpadToken) UnpackERC20InvalidApproverError(raw []byte) (*LaunchpadTokenERC20InvalidApprover, error) {
	out := new(LaunchpadTokenERC20InvalidApprover)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC20InvalidApprover", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC20InvalidCap represents a ERC20InvalidCap error raised by the LaunchpadToken contract.
type LaunchpadTokenERC20InvalidCap struct {
	Cap *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InvalidCap(uint256 cap)
func LaunchpadTokenERC20InvalidCapErrorID() common.Hash {
	return common.HexToHash("0x392e1e27cbe1cbe0653ae0435ec8f503f6a25b76c3c7164a5cacb005b0b68677")
}

// UnpackERC20InvalidCapError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InvalidCap(uint256 cap)
func (launchpadToken *LaunchpadToken) UnpackERC20InvalidCapError(raw []byte) (*LaunchpadTokenERC20InvalidCap, error) {
	out := new(LaunchpadTokenERC20InvalidCap)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC20InvalidCap", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC20InvalidReceiver represents a ERC20InvalidReceiver error raised by the LaunchpadToken contract.
type LaunchpadTokenERC20InvalidReceiver struct {
	Receiver common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InvalidReceiver(address receiver)
func LaunchpadTokenERC20InvalidReceiverErrorID() common.Hash {
	return common.HexToHash("0xec442f055133b72f3b2f9f0bb351c406b178527de2040a7d1feb4e058771f613")
}

// UnpackERC20InvalidReceiverError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InvalidReceiver(address receiver)
func (launchpadToken *LaunchpadToken) UnpackERC20InvalidReceiverError(raw []byte) (*LaunchpadTokenERC20InvalidReceiver, error) {
	out := new(LaunchpadTokenERC20InvalidReceiver)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC20InvalidReceiver", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC20InvalidSender represents a ERC20InvalidSender error raised by the LaunchpadToken contract.
type LaunchpadTokenERC20InvalidSender struct {
	Sender common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InvalidSender(address sender)
func LaunchpadTokenERC20InvalidSenderErrorID() common.Hash {
	return common.HexToHash("0x96c6fd1edd0cd6ef7ff0ecc0facdf53148dc0048b57fe58af65755250a7a96bd")
}

// UnpackERC20InvalidSenderError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InvalidSender(address sender)
func (launchpadToken *LaunchpadToken) UnpackERC20InvalidSenderError(raw []byte) (*LaunchpadTokenERC20InvalidSender, error) {
	out := new(LaunchpadTokenERC20InvalidSender)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC20InvalidSender", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC20InvalidSpender represents a ERC20InvalidSpender error raised by the LaunchpadToken contract.
type LaunchpadTokenERC20InvalidSpender struct {
	Spender common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InvalidSpender(address spender)
func LaunchpadTokenERC20InvalidSpenderErrorID() common.Hash {
	return common.HexToHash("0x94280d62c347d8d9f4d59a76ea321452406db88df38e0c9da304f58b57b373a2")
}

// UnpackERC20InvalidSpenderError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InvalidSpender(address spender)
func (launchpadToken *LaunchpadToken) UnpackERC20InvalidSpenderError(raw []byte) (*LaunchpadTokenERC20InvalidSpender, error) {
	out := new(LaunchpadTokenERC20InvalidSpender)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC20InvalidSpender", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC2612ExpiredSignature represents a ERC2612ExpiredSignature error raised by the LaunchpadToken contract.
type LaunchpadTokenERC2612ExpiredSignature struct {
	Deadline *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC2612ExpiredSignature(uint256 deadline)
func LaunchpadTokenERC2612ExpiredSignatureErrorID() common.Hash {
	return common.HexToHash("0x627913023c184eaad13735d5a3d2657ae76ec9a872a70e0fc57522ef1a114d58")
}

// UnpackERC2612ExpiredSignatureError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC2612ExpiredSignature(uint256 deadline)
func (launchpadToken *LaunchpadToken) UnpackERC2612ExpiredSignatureError(raw []byte) (*LaunchpadTokenERC2612ExpiredSignature, error) {
	out := new(LaunchpadTokenERC2612ExpiredSignature)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC2612ExpiredSignature", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenERC2612InvalidSigner represents a ERC2612InvalidSigner error raised by the LaunchpadToken contract.
type LaunchpadTokenERC2612InvalidSigner struct {
	Signer common.Address
	Owner  common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC2612InvalidSigner(address signer, address owner)
func LaunchpadTokenERC2612InvalidSignerErrorID() common.Hash {
	return common.HexToHash("0x4b800e463b323b1d856edf9dec70329a639d13874a57f5c28219ff57128756db")
}

// UnpackERC2612InvalidSignerError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC2612InvalidSigner(address signer, address owner)
func (launchpadToken *LaunchpadToken) UnpackERC2612InvalidSignerError(raw []byte) (*LaunchpadTokenERC2612InvalidSigner, error) {
	out := new(LaunchpadTokenERC2612InvalidSigner)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ERC2612InvalidSigner", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenEnforcedPause represents a EnforcedPause error raised by the LaunchpadToken contract.
type LaunchpadTokenEnforcedPause struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error EnforcedPause()
func LaunchpadTokenEnforcedPauseErrorID() common.Hash {
	return common.HexToHash("0xd93c0665d6c96d04a8f174024fc4ddd66c250604aff22bbec808de86dd3637e3")
}

// UnpackEnforcedPauseError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error EnforcedPause()
func (launchpadToken *LaunchpadToken) UnpackEnforcedPauseError(raw []byte) (*LaunchpadTokenEnforcedPause, error) {
	out := new(LaunchpadTokenEnforcedPause)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "EnforcedPause", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenExceedsMaximum represents a ExceedsMaximum error raised by the LaunchpadToken contract.
type LaunchpadTokenExceedsMaximum struct {
	Provided   *big.Int
	MaxAllowed *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ExceedsMaximum(uint256 provided, uint256 maxAllowed)
func LaunchpadTokenExceedsMaximumErrorID() common.Hash {
	return common.HexToHash("0x5be80fdf02e4ac86e77f1647400621a88f941e08f7384d7da6a80c553e50b7c2")
}

// UnpackExceedsMaximumError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ExceedsMaximum(uint256 provided, uint256 maxAllowed)
func (launchpadToken *LaunchpadToken) UnpackExceedsMaximumError(raw []byte) (*LaunchpadTokenExceedsMaximum, error) {
	out := new(LaunchpadTokenExceedsMaximum)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ExceedsMaximum", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenExpectedPause represents a ExpectedPause error raised by the LaunchpadToken contract.
type LaunchpadTokenExpectedPause struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ExpectedPause()
func LaunchpadTokenExpectedPauseErrorID() common.Hash {
	return common.HexToHash("0x8dfc202bcfe9a735b559bee70674422512bc5c30f687046ae8778315fb81da44")
}

// UnpackExpectedPauseError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ExpectedPause()
func (launchpadToken *LaunchpadToken) UnpackExpectedPauseError(raw []byte) (*LaunchpadTokenExpectedPause, error) {
	out := new(LaunchpadTokenExpectedPause)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ExpectedPause", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenExpiredDeadline represents a ExpiredDeadline error raised by the LaunchpadToken contract.
type LaunchpadTokenExpiredDeadline struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ExpiredDeadline()
func LaunchpadTokenExpiredDeadlineErrorID() common.Hash {
	return common.HexToHash("0xf87d92715f9f499ee1f1b5103829c3f258302333a0a10d428c7dc3a9097db9b1")
}

// UnpackExpiredDeadlineError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ExpiredDeadline()
func (launchpadToken *LaunchpadToken) UnpackExpiredDeadlineError(raw []byte) (*LaunchpadTokenExpiredDeadline, error) {
	out := new(LaunchpadTokenExpiredDeadline)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "ExpiredDeadline", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenFailedCall represents a FailedCall error raised by the LaunchpadToken contract.
type LaunchpadTokenFailedCall struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error FailedCall()
func LaunchpadTokenFailedCallErrorID() common.Hash {
	return common.HexToHash("0xd6bda27508c0fb6d8a39b4b122878dab26f731a7d4e4abe711dd3731899052a4")
}

// UnpackFailedCallError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error FailedCall()
func (launchpadToken *LaunchpadToken) UnpackFailedCallError(raw []byte) (*LaunchpadTokenFailedCall, error) {
	out := new(LaunchpadTokenFailedCall)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "FailedCall", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenInvalidAccountNonce represents a InvalidAccountNonce error raised by the LaunchpadToken contract.
type LaunchpadTokenInvalidAccountNonce struct {
	Account      common.Address
	CurrentNonce *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidAccountNonce(address account, uint256 currentNonce)
func LaunchpadTokenInvalidAccountNonceErrorID() common.Hash {
	return common.HexToHash("0x752d88c0de02638abf10e8e31861e4c68dc1f3a1e7d840e580683f2c282bfc7a")
}

// UnpackInvalidAccountNonceError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidAccountNonce(address account, uint256 currentNonce)
func (launchpadToken *LaunchpadToken) UnpackInvalidAccountNonceError(raw []byte) (*LaunchpadTokenInvalidAccountNonce, error) {
	out := new(LaunchpadTokenInvalidAccountNonce)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "InvalidAccountNonce", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenInvalidDecimals represents a InvalidDecimals error raised by the LaunchpadToken contract.
type LaunchpadTokenInvalidDecimals struct {
	Decimals uint8
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidDecimals(uint8 decimals)
func LaunchpadTokenInvalidDecimalsErrorID() common.Hash {
	return common.HexToHash("0xca95039179831387d9f88b29bca783e0c56dadbcb272cbea828e4360d684fbec")
}

// UnpackInvalidDecimalsError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidDecimals(uint8 decimals)
func (launchpadToken *LaunchpadToken) UnpackInvalidDecimalsError(raw []byte) (*LaunchpadTokenInvalidDecimals, error) {
	out := new(LaunchpadTokenInvalidDecimals)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "InvalidDecimals", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenInvalidNonce represents a InvalidNonce error raised by the LaunchpadToken contract.
type LaunchpadTokenInvalidNonce struct {
	UsedNonce *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidNonce(uint256 usedNonce)
func LaunchpadTokenInvalidNonceErrorID() common.Hash {
	return common.HexToHash("0xb1373a6c05dd08f3c6f89b203b8094606d574b19c219669fa95ce5a34fa2f81b")
}

// UnpackInvalidNonceError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidNonce(uint256 usedNonce)
func (launchpadToken *LaunchpadToken) UnpackInvalidNonceError(raw []byte) (*LaunchpadTokenInvalidNonce, error) {
	out := new(LaunchpadTokenInvalidNonce)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "InvalidNonce", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenInvalidRecipientAndAmount represents a InvalidRecipientAndAmount error raised by the LaunchpadToken contract.
type LaunchpadTokenInvalidRecipientAndAmount struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidRecipientAndAmount()
func LaunchpadTokenInvalidRecipientAndAmountErrorID() common.Hash {
	return common.HexToHash("0xa1984250202ed6b682a199cd98b6768b386a59321f1fcd1453aa6e4253b4fce0")
}

// UnpackInvalidRecipientAndAmountError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidRecipientAndAmount()
func (launchpadToken *LaunchpadToken) UnpackInvalidRecipientAndAmountError(raw []byte) (*LaunchpadTokenInvalidRecipientAndAmount, error) {
	out := new(LaunchpadTokenInvalidRecipientAndAmount)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "InvalidRecipientAndAmount", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenInvalidShortString represents a InvalidShortString error raised by the LaunchpadToken contract.
type LaunchpadTokenInvalidShortString struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidShortString()
func LaunchpadTokenInvalidShortStringErrorID() common.Hash {
	return common.HexToHash("0xb3512b0c6163e5f0bafab72bb631b9d58cd7a731b082f910338aa21c83d5c274")
}

// UnpackInvalidShortStringError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidShortString()
func (launchpadToken *LaunchpadToken) UnpackInvalidShortStringError(raw []byte) (*LaunchpadTokenInvalidShortString, error) {
	out := new(LaunchpadTokenInvalidShortString)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "InvalidShortString", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenOwnableInvalidOwner represents a OwnableInvalidOwner error raised by the LaunchpadToken contract.
type LaunchpadTokenOwnableInvalidOwner struct {
	Owner common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OwnableInvalidOwner(address owner)
func LaunchpadTokenOwnableInvalidOwnerErrorID() common.Hash {
	return common.HexToHash("0x1e4fbdf7f3ef8bcaa855599e3abf48b232380f183f08f6f813d9ffa5bd585188")
}

// UnpackOwnableInvalidOwnerError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OwnableInvalidOwner(address owner)
func (launchpadToken *LaunchpadToken) UnpackOwnableInvalidOwnerError(raw []byte) (*LaunchpadTokenOwnableInvalidOwner, error) {
	out := new(LaunchpadTokenOwnableInvalidOwner)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "OwnableInvalidOwner", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenOwnableUnauthorizedAccount represents a OwnableUnauthorizedAccount error raised by the LaunchpadToken contract.
type LaunchpadTokenOwnableUnauthorizedAccount struct {
	Account common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OwnableUnauthorizedAccount(address account)
func LaunchpadTokenOwnableUnauthorizedAccountErrorID() common.Hash {
	return common.HexToHash("0x118cdaa7a341953d1887a2245fd6665d741c67c8c50581daa59e1d03373fa188")
}

// UnpackOwnableUnauthorizedAccountError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OwnableUnauthorizedAccount(address account)
func (launchpadToken *LaunchpadToken) UnpackOwnableUnauthorizedAccountError(raw []byte) (*LaunchpadTokenOwnableUnauthorizedAccount, error) {
	out := new(LaunchpadTokenOwnableUnauthorizedAccount)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "OwnableUnauthorizedAccount", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// LaunchpadTokenStringTooLong represents a StringTooLong error raised by the LaunchpadToken contract.
type LaunchpadTokenStringTooLong struct {
	Str string
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error StringTooLong(string str)
func LaunchpadTokenStringTooLongErrorID() common.Hash {
	return common.HexToHash("0x305a27a93f8e33b7392df0a0f91d6fc63847395853c45991eec52dbf24d72381")
}

// UnpackStringTooLongError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error StringTooLong(string str)
func (launchpadToken *LaunchpadToken) UnpackStringTooLongError(raw []byte) (*LaunchpadTokenStringTooLong, error) {
	out := new(LaunchpadTokenStringTooLong)
	if err := launchpadToken.abi.UnpackIntoInterface(out, "StringTooLong", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// UnpackEvent unpacks event log based on topic0.
func (launchpadToken *LaunchpadToken) UnpackEvent(log *types.Log) (interface {
	ContractEventName() string
	Topic0() common.Hash
}, error) {
	var mismatch = errors.New("event signature mismatch")
	if len(log.Topics) == 0 {
		return nil, mismatch
	}
	topic0 := log.Topics[0]
	if topic0 == launchpadToken.abi.Events["AccountFrozen"].ID {
		return launchpadToken.UnpackAccountFrozenEvent(log)
	}
	if topic0 == launchpadToken.abi.Events["AccountUnfrozen"].ID {
		return launchpadToken.UnpackAccountUnfrozenEvent(log)
	}
	if topic0 == launchpadToken.abi.Events["Approval"].ID {
		return launchpadToken.UnpackApprovalEvent(log)
	}
	if topic0 == launchpadToken.abi.Events["EIP712DomainChanged"].ID {
		return launchpadToken.UnpackEIP712DomainChangedEvent(log)
	}
	if topic0 == launchpadToken.abi.Events["Metadata"].ID {
		return launchpadToken.UnpackMetadataEvent(log)
	}
	if topic0 == launchpadToken.abi.Events["OwnershipTransferred"].ID {
		return launchpadToken.UnpackOwnershipTransferredEvent(log)
	}
	if topic0 == launchpadToken.abi.Events["Paused"].ID {
		return launchpadToken.UnpackPausedEvent(log)
	}
	if topic0 == launchpadToken.abi.Events["RoleGranted"].ID {
		return launchpadToken.UnpackRoleGrantedEvent(log)
	}
	if topic0 == launchpadToken.abi.Events["RoleRevoked"].ID {
		return launchpadToken.UnpackRoleRevokedEvent(log)
	}
	if topic0 == launchpadToken.abi.Events["Transfer"].ID {
		return launchpadToken.UnpackTransferEvent(log)
	}
	if topic0 == launchpadToken.abi.Events["Unpaused"].ID {
		return launchpadToken.UnpackUnpausedEvent(log)
	}
	return nil, mismatch
}

// LaunchpadTokenAccountFrozenTopic0 returns the hash of the event signature.
//
// Solidity: event AccountFrozen(address freezer, address[] account)
func LaunchpadTokenAccountFrozenTopic0() common.Hash {
	return common.HexToHash("0x82f9844213cbddb52f5d973e032f25cc16f78021403105f158a843c27c03b772")
}

// LaunchpadTokenAccountUnfrozenTopic0 returns the hash of the event signature.
//
// Solidity: event AccountUnfrozen(address unfreezer, address[] account)
func LaunchpadTokenAccountUnfrozenTopic0() common.Hash {
	return common.HexToHash("0x8e0af846907930e12abb2b348e565249182cc55038df9d157b919761e279156e")
}

// LaunchpadTokenApprovalTopic0 returns the hash of the event signature.
//
// Solidity: event Approval(address owner, address spender, uint256 value)
func LaunchpadTokenApprovalTopic0() common.Hash {
	return common.HexToHash("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925")
}

// LaunchpadTokenEIP712DomainChangedTopic0 returns the hash of the event signature.
//
// Solidity: event EIP712DomainChanged()
func LaunchpadTokenEIP712DomainChangedTopic0() common.Hash {
	return common.HexToHash("0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31")
}

// LaunchpadTokenMetadataTopic0 returns the hash of the event signature.
//
// Solidity: event Metadata(string metadata)
func LaunchpadTokenMetadataTopic0() common.Hash {
	return common.HexToHash("0x5173fe747f9f833408c20ff43d716a3c7f95076b22042fa160c88a1a05458dc4")
}

// LaunchpadTokenOwnershipTransferredTopic0 returns the hash of the event signature.
//
// Solidity: event OwnershipTransferred(address previousOwner, address newOwner)
func LaunchpadTokenOwnershipTransferredTopic0() common.Hash {
	return common.HexToHash("0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0")
}

// LaunchpadTokenPausedTopic0 returns the hash of the event signature.
//
// Solidity: event Paused(address account)
func LaunchpadTokenPausedTopic0() common.Hash {
	return common.HexToHash("0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258")
}

// LaunchpadTokenRoleGrantedTopic0 returns the hash of the event signature.
//
// Solidity: event RoleGranted(bytes32 role, address account, address operator)
func LaunchpadTokenRoleGrantedTopic0() common.Hash {
	return common.HexToHash("0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d")
}

// LaunchpadTokenRoleRevokedTopic0 returns the hash of the event signature.
//
// Solidity: event RoleRevoked(bytes32 role, address account, address operator)
func LaunchpadTokenRoleRevokedTopic0() common.Hash {
	return common.HexToHash("0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b")
}

// LaunchpadTokenTransferTopic0 returns the hash of the event signature.
//
// Solidity: event Transfer(address from, address to, uint256 value)
func LaunchpadTokenTransferTopic0() common.Hash {
	return common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
}

// LaunchpadTokenUnpausedTopic0 returns the hash of the event signature.
//
// Solidity: event Unpaused(address account)
func LaunchpadTokenUnpausedTopic0() common.Hash {
	return common.HexToHash("0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa")
}

// DOMAINSEPARATORMethodID returns the method ID for DOMAIN_SEPARATOR (0x3644e515).
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (launchpadToken *LaunchpadToken) DOMAINSEPARATORMethodID() [4]byte {
	return [4]byte{0x36, 0x44, 0xe5, 0x15}
}

// GRANTOPERATIONMethodID returns the method ID for GRANT_OPERATION (0xfb06b36b).
//
// Solidity: function GRANT_OPERATION() view returns(bytes32)
func (launchpadToken *LaunchpadToken) GRANTOPERATIONMethodID() [4]byte {
	return [4]byte{0xfb, 0x06, 0xb3, 0x6b}
}

// MANAGEROLEMethodID returns the method ID for MANAGE_ROLE (0x60a4b76a).
//
// Solidity: function MANAGE_ROLE() view returns(bytes32)
func (launchpadToken *LaunchpadToken) MANAGEROLEMethodID() [4]byte {
	return [4]byte{0x60, 0xa4, 0xb7, 0x6a}
}

// MINTROLEMethodID returns the method ID for MINT_ROLE (0xe9a9c850).
//
// Solidity: function MINT_ROLE() view returns(bytes32)
func (launchpadToken *LaunchpadToken) MINTROLEMethodID() [4]byte {
	return [4]byte{0xe9, 0xa9, 0xc8, 0x50}
}

// REVOKEOPERATIONMethodID returns the method ID for REVOKE_OPERATION (0x8416e81d).
//
// Solidity: function REVOKE_OPERATION() view returns(bytes32)
func (launchpadToken *LaunchpadToken) REVOKEOPERATIONMethodID() [4]byte {
	return [4]byte{0x84, 0x16, 0xe8, 0x1d}
}

// AllowanceMethodID returns the method ID for allowance (0xdd62ed3e).
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (launchpadToken *LaunchpadToken) AllowanceMethodID() [4]byte {
	return [4]byte{0xdd, 0x62, 0xed, 0x3e}
}

// ApproveMethodID returns the method ID for approve (0x095ea7b3).
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (launchpadToken *LaunchpadToken) ApproveMethodID() [4]byte {
	return [4]byte{0x09, 0x5e, 0xa7, 0xb3}
}

// BalanceOfMethodID returns the method ID for balanceOf (0x70a08231).
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (launchpadToken *LaunchpadToken) BalanceOfMethodID() [4]byte {
	return [4]byte{0x70, 0xa0, 0x82, 0x31}
}

// BatchTransferMethodID returns the method ID for batchTransfer (0x88d695b2).
//
// Solidity: function batchTransfer(address[] toList, uint256[] amountList) returns()
func (launchpadToken *LaunchpadToken) BatchTransferMethodID() [4]byte {
	return [4]byte{0x88, 0xd6, 0x95, 0xb2}
}

// BurnMethodID returns the method ID for burn (0x42966c68).
//
// Solidity: function burn(uint256 amount) returns()
func (launchpadToken *LaunchpadToken) BurnMethodID() [4]byte {
	return [4]byte{0x42, 0x96, 0x6c, 0x68}
}

// CapMethodID returns the method ID for cap (0x355274ea).
//
// Solidity: function cap() view returns(uint256)
func (launchpadToken *LaunchpadToken) CapMethodID() [4]byte {
	return [4]byte{0x35, 0x52, 0x74, 0xea}
}

// DecimalsMethodID returns the method ID for decimals (0x313ce567).
//
// Solidity: function decimals() view returns(uint8)
func (launchpadToken *LaunchpadToken) DecimalsMethodID() [4]byte {
	return [4]byte{0x31, 0x3c, 0xe5, 0x67}
}

// LaunchpadTokenEip712DomainMethodID returns the method ID for eip712Domain (0x84b0196e).
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (launchpadToken *LaunchpadToken) LaunchpadTokenEip712DomainMethodID() [4]byte {
	return [4]byte{0x84, 0xb0, 0x19, 0x6e}
}

// FreezeAccountMethodID returns the method ID for freezeAccount (0x536d2277).
//
// Solidity: function freezeAccount(address[] addresses) returns()
func (launchpadToken *LaunchpadToken) FreezeAccountMethodID() [4]byte {
	return [4]byte{0x53, 0x6d, 0x22, 0x77}
}

// GrantRoleMethodID returns the method ID for grantRole (0x2f2ff15d).
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (launchpadToken *LaunchpadToken) GrantRoleMethodID() [4]byte {
	return [4]byte{0x2f, 0x2f, 0xf1, 0x5d}
}

// GrantRoleBySignatureMethodID returns the method ID for grantRoleBySignature (0xd61d2671).
//
// Solidity: function grantRoleBySignature(string roleString, address target, uint256 deadline, uint256 nonce, bytes signature, address signer) returns()
func (launchpadToken *LaunchpadToken) GrantRoleBySignatureMethodID() [4]byte {
	return [4]byte{0xd6, 0x1d, 0x26, 0x71}
}

// HasRoleMethodID returns the method ID for hasRole (0x91d14854).
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (launchpadToken *LaunchpadToken) HasRoleMethodID() [4]byte {
	return [4]byte{0x91, 0xd1, 0x48, 0x54}
}

// InitialSupplyMethodID returns the method ID for initialSupply (0x378dc3dc).
//
// Solidity: function initialSupply() view returns(uint256)
func (launchpadToken *LaunchpadToken) InitialSupplyMethodID() [4]byte {
	return [4]byte{0x37, 0x8d, 0xc3, 0xdc}
}

// IsFrozenMethodID returns the method ID for isFrozen (0xe5839836).
//
// Solidity: function isFrozen(address account) view returns(bool)
func (launchpadToken *LaunchpadToken) IsFrozenMethodID() [4]byte {
	return [4]byte{0xe5, 0x83, 0x98, 0x36}
}

// MetadataMethodID returns the method ID for metadata (0x392f37e9).
//
// Solidity: function metadata() view returns(string)
func (launchpadToken *LaunchpadToken) MetadataMethodID() [4]byte {
	return [4]byte{0x39, 0x2f, 0x37, 0xe9}
}

// MintMethodID returns the method ID for mint (0x40c10f19).
//
// Solidity: function mint(address to, uint256 amount) returns()
func (launchpadToken *LaunchpadToken) MintMethodID() [4]byte {
	return [4]byte{0x40, 0xc1, 0x0f, 0x19}
}

// MulticallMethodID returns the method ID for multicall (0xac9650d8).
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (launchpadToken *LaunchpadToken) MulticallMethodID() [4]byte {
	return [4]byte{0xac, 0x96, 0x50, 0xd8}
}

// NameMethodID returns the method ID for name (0x06fdde03).
//
// Solidity: function name() view returns(string)
func (launchpadToken *LaunchpadToken) NameMethodID() [4]byte {
	return [4]byte{0x06, 0xfd, 0xde, 0x03}
}

// NoncesMethodID returns the method ID for nonces (0x502e1a16).
//
// Solidity: function nonces(address , uint256 ) view returns(bool)
func (launchpadToken *LaunchpadToken) NoncesMethodID() [4]byte {
	return [4]byte{0x50, 0x2e, 0x1a, 0x16}
}

// Nonces0MethodID returns the method ID for nonces0 (0x7ecebe00).
//
// Solidity: function nonces(address owner) view returns(uint256)
func (launchpadToken *LaunchpadToken) Nonces0MethodID() [4]byte {
	return [4]byte{0x7e, 0xce, 0xbe, 0x00}
}

// OwnerMethodID returns the method ID for owner (0x8da5cb5b).
//
// Solidity: function owner() view returns(address)
func (launchpadToken *LaunchpadToken) OwnerMethodID() [4]byte {
	return [4]byte{0x8d, 0xa5, 0xcb, 0x5b}
}

// PauseMethodID returns the method ID for pause (0x8456cb59).
//
// Solidity: function pause() returns()
func (launchpadToken *LaunchpadToken) PauseMethodID() [4]byte {
	return [4]byte{0x84, 0x56, 0xcb, 0x59}
}

// PausedMethodID returns the method ID for paused (0x5c975abb).
//
// Solidity: function paused() view returns(bool)
func (launchpadToken *LaunchpadToken) PausedMethodID() [4]byte {
	return [4]byte{0x5c, 0x97, 0x5a, 0xbb}
}

// PermitMethodID returns the method ID for permit (0xd505accf).
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (launchpadToken *LaunchpadToken) PermitMethodID() [4]byte {
	return [4]byte{0xd5, 0x05, 0xac, 0xcf}
}

// RenounceOwnershipMethodID returns the method ID for renounceOwnership (0x715018a6).
//
// Solidity: function renounceOwnership() returns()
func (launchpadToken *LaunchpadToken) RenounceOwnershipMethodID() [4]byte {
	return [4]byte{0x71, 0x50, 0x18, 0xa6}
}

// RevokeRoleMethodID returns the method ID for revokeRole (0xd547741f).
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (launchpadToken *LaunchpadToken) RevokeRoleMethodID() [4]byte {
	return [4]byte{0xd5, 0x47, 0x74, 0x1f}
}

// RevokeRoleBySignatureMethodID returns the method ID for revokeRoleBySignature (0xe0f09f78).
//
// Solidity: function revokeRoleBySignature(string roleString, address target, uint256 deadline, uint256 nonce, bytes signature, address signer) returns()
func (launchpadToken *LaunchpadToken) RevokeRoleBySignatureMethodID() [4]byte {
	return [4]byte{0xe0, 0xf0, 0x9f, 0x78}
}

// SetMetadataMethodID returns the method ID for setMetadata (0xa49a1e7d).
//
// Solidity: function setMetadata(string metadata_) returns()
func (launchpadToken *LaunchpadToken) SetMetadataMethodID() [4]byte {
	return [4]byte{0xa4, 0x9a, 0x1e, 0x7d}
}

// SymbolMethodID returns the method ID for symbol (0x95d89b41).
//
// Solidity: function symbol() view returns(string)
func (launchpadToken *LaunchpadToken) SymbolMethodID() [4]byte {
	return [4]byte{0x95, 0xd8, 0x9b, 0x41}
}

// TotalSupplyMethodID returns the method ID for totalSupply (0x18160ddd).
//
// Solidity: function totalSupply() view returns(uint256)
func (launchpadToken *LaunchpadToken) TotalSupplyMethodID() [4]byte {
	return [4]byte{0x18, 0x16, 0x0d, 0xdd}
}

// TransferMethodID returns the method ID for transfer (0xa9059cbb).
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (launchpadToken *LaunchpadToken) TransferMethodID() [4]byte {
	return [4]byte{0xa9, 0x05, 0x9c, 0xbb}
}

// TransferFromMethodID returns the method ID for transferFrom (0x23b872dd).
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (launchpadToken *LaunchpadToken) TransferFromMethodID() [4]byte {
	return [4]byte{0x23, 0xb8, 0x72, 0xdd}
}

// TransferOwnershipMethodID returns the method ID for transferOwnership (0xf2fde38b).
//
// Solidity: function transferOwnership(address newOwner) returns()
func (launchpadToken *LaunchpadToken) TransferOwnershipMethodID() [4]byte {
	return [4]byte{0xf2, 0xfd, 0xe3, 0x8b}
}

// UnfreezeAccountMethodID returns the method ID for unfreezeAccount (0xfd080c58).
//
// Solidity: function unfreezeAccount(address[] addresses) returns()
func (launchpadToken *LaunchpadToken) UnfreezeAccountMethodID() [4]byte {
	return [4]byte{0xfd, 0x08, 0x0c, 0x58}
}

// UnpauseMethodID returns the method ID for unpause (0x3f4ba83a).
//
// Solidity: function unpause() returns()
func (launchpadToken *LaunchpadToken) UnpauseMethodID() [4]byte {
	return [4]byte{0x3f, 0x4b, 0xa8, 0x3a}
}

// UnpackInputDOMAINSEPARATOR unpacks the input data for the DOMAIN_SEPARATOR method.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (launchpadToken *LaunchpadToken) UnpackInputDOMAINSEPARATOR(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["DOMAIN_SEPARATOR"]
	if !ok {
		return errors.New("method 'DOMAIN_SEPARATOR' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputGRANTOPERATION unpacks the input data for the GRANT_OPERATION method.
//
// Solidity: function GRANT_OPERATION() view returns(bytes32)
func (launchpadToken *LaunchpadToken) UnpackInputGRANTOPERATION(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["GRANT_OPERATION"]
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
func (launchpadToken *LaunchpadToken) UnpackInputMANAGEROLE(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["MANAGE_ROLE"]
	if !ok {
		return errors.New("method 'MANAGE_ROLE' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputMINTROLE unpacks the input data for the MINT_ROLE method.
//
// Solidity: function MINT_ROLE() view returns(bytes32)
func (launchpadToken *LaunchpadToken) UnpackInputMINTROLE(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["MINT_ROLE"]
	if !ok {
		return errors.New("method 'MINT_ROLE' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputREVOKEOPERATION unpacks the input data for the REVOKE_OPERATION method.
//
// Solidity: function REVOKE_OPERATION() view returns(bytes32)
func (launchpadToken *LaunchpadToken) UnpackInputREVOKEOPERATION(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["REVOKE_OPERATION"]
	if !ok {
		return errors.New("method 'REVOKE_OPERATION' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputAllowance unpacks the input data for the allowance method.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackInputAllowance(callData []byte) (owner common.Address, spender common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["allowance"]
	if !ok {
		return common.Address{}, common.Address{}, errors.New("method 'allowance' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, common.Address{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, common.Address{}, err
	}
	owner = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	spender = *abi.ConvertType(arguments[1], new(common.Address)).(*common.Address)
	return owner, spender, nil
}

// UnpackInputApprove unpacks the input data for the approve method.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (launchpadToken *LaunchpadToken) UnpackInputApprove(callData []byte) (spender common.Address, value *big.Int, err error) {
	method, ok := launchpadToken.abi.Methods["approve"]
	if !ok {
		return common.Address{}, nil, errors.New("method 'approve' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, nil, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, nil, err
	}
	spender = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	value = abi.ConvertType(arguments[1], new(big.Int)).(*big.Int)
	return spender, value, nil
}

// UnpackInputBalanceOf unpacks the input data for the balanceOf method.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackInputBalanceOf(callData []byte) (account common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["balanceOf"]
	if !ok {
		return common.Address{}, errors.New("method 'balanceOf' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, err
	}
	account = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	return account, nil
}

// UnpackInputBatchTransfer unpacks the input data for the batchTransfer method.
//
// Solidity: function batchTransfer(address[] toList, uint256[] amountList) returns()
func (launchpadToken *LaunchpadToken) UnpackInputBatchTransfer(callData []byte) (toList []common.Address, amountList []*big.Int, err error) {
	method, ok := launchpadToken.abi.Methods["batchTransfer"]
	if !ok {
		return nil, nil, errors.New("method 'batchTransfer' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return nil, nil, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return nil, nil, err
	}
	toList = abi.ConvertType(arguments[0], new([]common.Address)).([]common.Address)
	amountList = abi.ConvertType(arguments[1], new([]*big.Int)).([]*big.Int)
	return toList, amountList, nil
}

// UnpackInputBurn unpacks the input data for the burn method.
//
// Solidity: function burn(uint256 amount) returns()
func (launchpadToken *LaunchpadToken) UnpackInputBurn(callData []byte) (amount *big.Int, err error) {
	method, ok := launchpadToken.abi.Methods["burn"]
	if !ok {
		return nil, errors.New("method 'burn' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return nil, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return nil, err
	}
	amount = abi.ConvertType(arguments[0], new(big.Int)).(*big.Int)
	return amount, nil
}

// UnpackInputCap unpacks the input data for the cap method.
//
// Solidity: function cap() view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackInputCap(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["cap"]
	if !ok {
		return errors.New("method 'cap' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputDecimals unpacks the input data for the decimals method.
//
// Solidity: function decimals() view returns(uint8)
func (launchpadToken *LaunchpadToken) UnpackInputDecimals(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["decimals"]
	if !ok {
		return errors.New("method 'decimals' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputLaunchpadTokenEip712Domain unpacks the input data for the eip712Domain method.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (launchpadToken *LaunchpadToken) UnpackInputLaunchpadTokenEip712Domain(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["eip712Domain"]
	if !ok {
		return errors.New("method 'eip712Domain' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputFreezeAccount unpacks the input data for the freezeAccount method.
//
// Solidity: function freezeAccount(address[] addresses) returns()
func (launchpadToken *LaunchpadToken) UnpackInputFreezeAccount(callData []byte) (addresses []common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["freezeAccount"]
	if !ok {
		return nil, errors.New("method 'freezeAccount' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return nil, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return nil, err
	}
	addresses = abi.ConvertType(arguments[0], new([]common.Address)).([]common.Address)
	return addresses, nil
}

// UnpackInputGrantRole unpacks the input data for the grantRole method.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (launchpadToken *LaunchpadToken) UnpackInputGrantRole(callData []byte) (role [32]byte, account common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["grantRole"]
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
func (launchpadToken *LaunchpadToken) UnpackInputGrantRoleBySignature(callData []byte) (roleString string, target common.Address, deadline *big.Int, nonce *big.Int, signature []byte, signer common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["grantRoleBySignature"]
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
func (launchpadToken *LaunchpadToken) UnpackInputHasRole(callData []byte) (role [32]byte, account common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["hasRole"]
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

// UnpackInputInitialSupply unpacks the input data for the initialSupply method.
//
// Solidity: function initialSupply() view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackInputInitialSupply(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["initialSupply"]
	if !ok {
		return errors.New("method 'initialSupply' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputIsFrozen unpacks the input data for the isFrozen method.
//
// Solidity: function isFrozen(address account) view returns(bool)
func (launchpadToken *LaunchpadToken) UnpackInputIsFrozen(callData []byte) (account common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["isFrozen"]
	if !ok {
		return common.Address{}, errors.New("method 'isFrozen' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, err
	}
	account = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	return account, nil
}

// UnpackInputMetadata unpacks the input data for the metadata method.
//
// Solidity: function metadata() view returns(string)
func (launchpadToken *LaunchpadToken) UnpackInputMetadata(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["metadata"]
	if !ok {
		return errors.New("method 'metadata' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputMint unpacks the input data for the mint method.
//
// Solidity: function mint(address to, uint256 amount) returns()
func (launchpadToken *LaunchpadToken) UnpackInputMint(callData []byte) (to common.Address, amount *big.Int, err error) {
	method, ok := launchpadToken.abi.Methods["mint"]
	if !ok {
		return common.Address{}, nil, errors.New("method 'mint' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, nil, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, nil, err
	}
	to = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	amount = abi.ConvertType(arguments[1], new(big.Int)).(*big.Int)
	return to, amount, nil
}

// UnpackInputMulticall unpacks the input data for the multicall method.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (launchpadToken *LaunchpadToken) UnpackInputMulticall(callData []byte) (data [][]byte, err error) {
	method, ok := launchpadToken.abi.Methods["multicall"]
	if !ok {
		return nil, errors.New("method 'multicall' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return nil, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return nil, err
	}
	data = abi.ConvertType(arguments[0], new([][]byte)).([][]byte)
	return data, nil
}

// UnpackInputName unpacks the input data for the name method.
//
// Solidity: function name() view returns(string)
func (launchpadToken *LaunchpadToken) UnpackInputName(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["name"]
	if !ok {
		return errors.New("method 'name' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputNonces unpacks the input data for the nonces method.
//
// Solidity: function nonces(address , uint256 ) view returns(bool)
func (launchpadToken *LaunchpadToken) UnpackInputNonces(callData []byte) (arg0 common.Address, arg1 *big.Int, err error) {
	method, ok := launchpadToken.abi.Methods["nonces"]
	if !ok {
		return common.Address{}, nil, errors.New("method 'nonces' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, nil, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, nil, err
	}
	arg0 = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	arg1 = abi.ConvertType(arguments[1], new(big.Int)).(*big.Int)
	return arg0, arg1, nil
}

// UnpackInputNonces0 unpacks the input data for the nonces0 method.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackInputNonces0(callData []byte) (owner common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["nonces0"]
	if !ok {
		return common.Address{}, errors.New("method 'nonces0' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, err
	}
	owner = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	return owner, nil
}

// UnpackInputOwner unpacks the input data for the owner method.
//
// Solidity: function owner() view returns(address)
func (launchpadToken *LaunchpadToken) UnpackInputOwner(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["owner"]
	if !ok {
		return errors.New("method 'owner' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputPause unpacks the input data for the pause method.
//
// Solidity: function pause() returns()
func (launchpadToken *LaunchpadToken) UnpackInputPause(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["pause"]
	if !ok {
		return errors.New("method 'pause' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputPaused unpacks the input data for the paused method.
//
// Solidity: function paused() view returns(bool)
func (launchpadToken *LaunchpadToken) UnpackInputPaused(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["paused"]
	if !ok {
		return errors.New("method 'paused' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputPermit unpacks the input data for the permit method.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (launchpadToken *LaunchpadToken) UnpackInputPermit(callData []byte) (owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte, err error) {
	method, ok := launchpadToken.abi.Methods["permit"]
	if !ok {
		return common.Address{}, common.Address{}, nil, nil, 0, [32]byte{}, [32]byte{}, errors.New("method 'permit' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, common.Address{}, nil, nil, 0, [32]byte{}, [32]byte{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, common.Address{}, nil, nil, 0, [32]byte{}, [32]byte{}, err
	}
	owner = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	spender = *abi.ConvertType(arguments[1], new(common.Address)).(*common.Address)
	value = abi.ConvertType(arguments[2], new(big.Int)).(*big.Int)
	deadline = abi.ConvertType(arguments[3], new(big.Int)).(*big.Int)
	v = *abi.ConvertType(arguments[4], new(uint8)).(*uint8)
	r = *abi.ConvertType(arguments[5], new([32]byte)).(*[32]byte)
	s = *abi.ConvertType(arguments[6], new([32]byte)).(*[32]byte)
	return owner, spender, value, deadline, v, r, s, nil
}

// UnpackInputRenounceOwnership unpacks the input data for the renounceOwnership method.
//
// Solidity: function renounceOwnership() returns()
func (launchpadToken *LaunchpadToken) UnpackInputRenounceOwnership(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["renounceOwnership"]
	if !ok {
		return errors.New("method 'renounceOwnership' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputRevokeRole unpacks the input data for the revokeRole method.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (launchpadToken *LaunchpadToken) UnpackInputRevokeRole(callData []byte) (role [32]byte, account common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["revokeRole"]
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
func (launchpadToken *LaunchpadToken) UnpackInputRevokeRoleBySignature(callData []byte) (roleString string, target common.Address, deadline *big.Int, nonce *big.Int, signature []byte, signer common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["revokeRoleBySignature"]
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

// UnpackInputSetMetadata unpacks the input data for the setMetadata method.
//
// Solidity: function setMetadata(string metadata_) returns()
func (launchpadToken *LaunchpadToken) UnpackInputSetMetadata(callData []byte) (metadata string, err error) {
	method, ok := launchpadToken.abi.Methods["setMetadata"]
	if !ok {
		return "", errors.New("method 'setMetadata' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return "", errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return "", err
	}
	metadata = *abi.ConvertType(arguments[0], new(string)).(*string)
	return metadata, nil
}

// UnpackInputSymbol unpacks the input data for the symbol method.
//
// Solidity: function symbol() view returns(string)
func (launchpadToken *LaunchpadToken) UnpackInputSymbol(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["symbol"]
	if !ok {
		return errors.New("method 'symbol' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputTotalSupply unpacks the input data for the totalSupply method.
//
// Solidity: function totalSupply() view returns(uint256)
func (launchpadToken *LaunchpadToken) UnpackInputTotalSupply(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["totalSupply"]
	if !ok {
		return errors.New("method 'totalSupply' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputTransfer unpacks the input data for the transfer method.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (launchpadToken *LaunchpadToken) UnpackInputTransfer(callData []byte) (to common.Address, amount *big.Int, err error) {
	method, ok := launchpadToken.abi.Methods["transfer"]
	if !ok {
		return common.Address{}, nil, errors.New("method 'transfer' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, nil, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, nil, err
	}
	to = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	amount = abi.ConvertType(arguments[1], new(big.Int)).(*big.Int)
	return to, amount, nil
}

// UnpackInputTransferFrom unpacks the input data for the transferFrom method.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (launchpadToken *LaunchpadToken) UnpackInputTransferFrom(callData []byte) (from common.Address, to common.Address, amount *big.Int, err error) {
	method, ok := launchpadToken.abi.Methods["transferFrom"]
	if !ok {
		return common.Address{}, common.Address{}, nil, errors.New("method 'transferFrom' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, common.Address{}, nil, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, common.Address{}, nil, err
	}
	from = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	to = *abi.ConvertType(arguments[1], new(common.Address)).(*common.Address)
	amount = abi.ConvertType(arguments[2], new(big.Int)).(*big.Int)
	return from, to, amount, nil
}

// UnpackInputTransferOwnership unpacks the input data for the transferOwnership method.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (launchpadToken *LaunchpadToken) UnpackInputTransferOwnership(callData []byte) (newOwner common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["transferOwnership"]
	if !ok {
		return common.Address{}, errors.New("method 'transferOwnership' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return common.Address{}, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return common.Address{}, err
	}
	newOwner = *abi.ConvertType(arguments[0], new(common.Address)).(*common.Address)
	return newOwner, nil
}

// UnpackInputUnfreezeAccount unpacks the input data for the unfreezeAccount method.
//
// Solidity: function unfreezeAccount(address[] addresses) returns()
func (launchpadToken *LaunchpadToken) UnpackInputUnfreezeAccount(callData []byte) (addresses []common.Address, err error) {
	method, ok := launchpadToken.abi.Methods["unfreezeAccount"]
	if !ok {
		return nil, errors.New("method 'unfreezeAccount' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return nil, errors.New("method signature mismatch")
	}
	arguments, err := method.Inputs.Unpack(callData[4:])
	if err != nil {
		return nil, err
	}
	addresses = abi.ConvertType(arguments[0], new([]common.Address)).([]common.Address)
	return addresses, nil
}

// UnpackInputUnpause unpacks the input data for the unpause method.
//
// Solidity: function unpause() returns()
func (launchpadToken *LaunchpadToken) UnpackInputUnpause(callData []byte) error {
	method, ok := launchpadToken.abi.Methods["unpause"]
	if !ok {
		return errors.New("method 'unpause' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event AccountFrozen(address freezer, address[] account)
func (LaunchpadTokenAccountFrozen) Topic0() common.Hash {
	return common.HexToHash("0x82f9844213cbddb52f5d973e032f25cc16f78021403105f158a843c27c03b772")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event AccountUnfrozen(address unfreezer, address[] account)
func (LaunchpadTokenAccountUnfrozen) Topic0() common.Hash {
	return common.HexToHash("0x8e0af846907930e12abb2b348e565249182cc55038df9d157b919761e279156e")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event Approval(address owner, address spender, uint256 value)
func (LaunchpadTokenApproval) Topic0() common.Hash {
	return common.HexToHash("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event EIP712DomainChanged()
func (LaunchpadTokenEIP712DomainChanged) Topic0() common.Hash {
	return common.HexToHash("0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event Metadata(string metadata)
func (LaunchpadTokenMetadata) Topic0() common.Hash {
	return common.HexToHash("0x5173fe747f9f833408c20ff43d716a3c7f95076b22042fa160c88a1a05458dc4")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event OwnershipTransferred(address previousOwner, address newOwner)
func (LaunchpadTokenOwnershipTransferred) Topic0() common.Hash {
	return common.HexToHash("0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event Paused(address account)
func (LaunchpadTokenPaused) Topic0() common.Hash {
	return common.HexToHash("0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event RoleGranted(bytes32 role, address account, address operator)
func (LaunchpadTokenRoleGranted) Topic0() common.Hash {
	return common.HexToHash("0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event RoleRevoked(bytes32 role, address account, address operator)
func (LaunchpadTokenRoleRevoked) Topic0() common.Hash {
	return common.HexToHash("0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event Transfer(address from, address to, uint256 value)
func (LaunchpadTokenTransfer) Topic0() common.Hash {
	return common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event Unpaused(address account)
func (LaunchpadTokenUnpaused) Topic0() common.Hash {
	return common.HexToHash("0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa")
}