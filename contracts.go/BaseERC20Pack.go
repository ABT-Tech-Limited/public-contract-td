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

// BaseERC20MetaData contains all meta data concerning the BaseERC20 contract.
var BaseERC20MetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ECDSAInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"ECDSAInvalidSignatureLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"ECDSAInvalidSignatureS\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"ERC2612ExpiredSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC2612InvalidSigner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"currentNonce\",\"type\":\"uint256\"}],\"name\":\"InvalidAccountNonce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidShortString\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"str\",\"type\":\"string\"}],\"name\":\"StringTooLong\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"freezer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"account\",\"type\":\"address[]\"}],\"name\":\"AccountFrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"unfreezer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"account\",\"type\":\"address[]\"}],\"name\":\"AccountUnfrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"metadata\",\"type\":\"string\"}],\"name\":\"Metadata\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"freezeAccount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"isFrozen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"metadata_\",\"type\":\"string\"}],\"name\":\"setMetadata\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"addresses\",\"type\":\"address[]\"}],\"name\":\"unfreezeAccount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "BaseERC20",
}

// BaseERC20 is an auto generated Go binding around an Ethereum contract.
type BaseERC20 struct {
	abi abi.ABI
}

// NewBaseERC20 creates a new instance of BaseERC20.
func NewBaseERC20() *BaseERC20 {
	parsed, err := BaseERC20MetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &BaseERC20{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *BaseERC20) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(string name, string symbol) returns()
func (baseERC20 *BaseERC20) PackConstructor(name string, symbol string) []byte {
	enc, err := baseERC20.abi.Pack("", name, symbol)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDOMAINSEPARATOR is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (baseERC20 *BaseERC20) PackDOMAINSEPARATOR() []byte {
	enc, err := baseERC20.abi.Pack("DOMAIN_SEPARATOR")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackDOMAINSEPARATOR is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (baseERC20 *BaseERC20) UnpackDOMAINSEPARATOR(data []byte) ([32]byte, error) {
	out, err := baseERC20.abi.Unpack("DOMAIN_SEPARATOR", data)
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
func (baseERC20 *BaseERC20) PackAllowance(owner common.Address, spender common.Address) []byte {
	enc, err := baseERC20.abi.Pack("allowance", owner, spender)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (baseERC20 *BaseERC20) UnpackAllowance(data []byte) (*big.Int, error) {
	out, err := baseERC20.abi.Unpack("allowance", data)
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
func (baseERC20 *BaseERC20) PackApprove(spender common.Address, value *big.Int) []byte {
	enc, err := baseERC20.abi.Pack("approve", spender, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackApprove is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (baseERC20 *BaseERC20) UnpackApprove(data []byte) (bool, error) {
	out, err := baseERC20.abi.Unpack("approve", data)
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
func (baseERC20 *BaseERC20) PackBalanceOf(account common.Address) []byte {
	enc, err := baseERC20.abi.Pack("balanceOf", account)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (baseERC20 *BaseERC20) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := baseERC20.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackBurn is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (baseERC20 *BaseERC20) PackBurn(amount *big.Int) []byte {
	enc, err := baseERC20.abi.Pack("burn", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDecimals is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (baseERC20 *BaseERC20) PackDecimals() []byte {
	enc, err := baseERC20.abi.Pack("decimals")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackDecimals is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (baseERC20 *BaseERC20) UnpackDecimals(data []byte) (uint8, error) {
	out, err := baseERC20.abi.Unpack("decimals", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, err
}

// PackBaseERC20Eip712Domain is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (baseERC20 *BaseERC20) PackBaseERC20Eip712Domain() []byte {
	enc, err := baseERC20.abi.Pack("eip712Domain")
	if err != nil {
		panic(err)
	}
	return enc
}

// BaseERC20Eip712DomainOutput serves as a container for the return parameters of contract
// method BaseERC20Eip712Domain.
type BaseERC20Eip712DomainOutput struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}

// UnpackBaseERC20Eip712Domain is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (baseERC20 *BaseERC20) UnpackBaseERC20Eip712Domain(data []byte) (BaseERC20Eip712DomainOutput, error) {
	out, err := baseERC20.abi.Unpack("eip712Domain", data)
	outstruct := new(BaseERC20Eip712DomainOutput)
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
func (baseERC20 *BaseERC20) PackFreezeAccount(addresses []common.Address) []byte {
	enc, err := baseERC20.abi.Pack("freezeAccount", addresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackIsFrozen is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe5839836.
//
// Solidity: function isFrozen(address account) view returns(bool)
func (baseERC20 *BaseERC20) PackIsFrozen(account common.Address) []byte {
	enc, err := baseERC20.abi.Pack("isFrozen", account)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackIsFrozen is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe5839836.
//
// Solidity: function isFrozen(address account) view returns(bool)
func (baseERC20 *BaseERC20) UnpackIsFrozen(data []byte) (bool, error) {
	out, err := baseERC20.abi.Unpack("isFrozen", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, err
}

// PackMint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40c10f19.
//
// Solidity: function mint(address to, uint256 amount) returns()
func (baseERC20 *BaseERC20) PackMint(to common.Address, amount *big.Int) []byte {
	enc, err := baseERC20.abi.Pack("mint", to, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackMulticall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (baseERC20 *BaseERC20) PackMulticall(data [][]byte) []byte {
	enc, err := baseERC20.abi.Pack("multicall", data)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackMulticall is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (baseERC20 *BaseERC20) UnpackMulticall(data []byte) ([][]byte, error) {
	out, err := baseERC20.abi.Unpack("multicall", data)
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
func (baseERC20 *BaseERC20) PackName() []byte {
	enc, err := baseERC20.abi.Pack("name")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackName is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (baseERC20 *BaseERC20) UnpackName(data []byte) (string, error) {
	out, err := baseERC20.abi.Unpack("name", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, err
}

// PackNonces is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (baseERC20 *BaseERC20) PackNonces(owner common.Address) []byte {
	enc, err := baseERC20.abi.Pack("nonces", owner)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackNonces is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (baseERC20 *BaseERC20) UnpackNonces(data []byte) (*big.Int, error) {
	out, err := baseERC20.abi.Unpack("nonces", data)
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
func (baseERC20 *BaseERC20) PackOwner() []byte {
	enc, err := baseERC20.abi.Pack("owner")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (baseERC20 *BaseERC20) UnpackOwner(data []byte) (common.Address, error) {
	out, err := baseERC20.abi.Unpack("owner", data)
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
func (baseERC20 *BaseERC20) PackPause() []byte {
	enc, err := baseERC20.abi.Pack("pause")
	if err != nil {
		panic(err)
	}
	return enc
}

// PackPaused is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (baseERC20 *BaseERC20) PackPaused() []byte {
	enc, err := baseERC20.abi.Pack("paused")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackPaused is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (baseERC20 *BaseERC20) UnpackPaused(data []byte) (bool, error) {
	out, err := baseERC20.abi.Unpack("paused", data)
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
func (baseERC20 *BaseERC20) PackPermit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) []byte {
	enc, err := baseERC20.abi.Pack("permit", owner, spender, value, deadline, v, r, s)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackRenounceOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (baseERC20 *BaseERC20) PackRenounceOwnership() []byte {
	enc, err := baseERC20.abi.Pack("renounceOwnership")
	if err != nil {
		panic(err)
	}
	return enc
}

// PackSetMetadata is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa49a1e7d.
//
// Solidity: function setMetadata(string metadata_) returns()
func (baseERC20 *BaseERC20) PackSetMetadata(metadata string) []byte {
	enc, err := baseERC20.abi.Pack("setMetadata", metadata)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackSymbol is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (baseERC20 *BaseERC20) PackSymbol() []byte {
	enc, err := baseERC20.abi.Pack("symbol")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackSymbol is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (baseERC20 *BaseERC20) UnpackSymbol(data []byte) (string, error) {
	out, err := baseERC20.abi.Unpack("symbol", data)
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
func (baseERC20 *BaseERC20) PackTotalSupply() []byte {
	enc, err := baseERC20.abi.Pack("totalSupply")
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackTotalSupply is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (baseERC20 *BaseERC20) UnpackTotalSupply(data []byte) (*big.Int, error) {
	out, err := baseERC20.abi.Unpack("totalSupply", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, err
}

// PackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (baseERC20 *BaseERC20) PackTransfer(to common.Address, value *big.Int) []byte {
	enc, err := baseERC20.abi.Pack("transfer", to, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackTransfer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (baseERC20 *BaseERC20) UnpackTransfer(data []byte) (bool, error) {
	out, err := baseERC20.abi.Unpack("transfer", data)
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
func (baseERC20 *BaseERC20) PackTransferFrom(from common.Address, to common.Address, amount *big.Int) []byte {
	enc, err := baseERC20.abi.Pack("transferFrom", from, to, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// UnpackTransferFrom is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (baseERC20 *BaseERC20) UnpackTransferFrom(data []byte) (bool, error) {
	out, err := baseERC20.abi.Unpack("transferFrom", data)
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
func (baseERC20 *BaseERC20) PackTransferOwnership(newOwner common.Address) []byte {
	enc, err := baseERC20.abi.Pack("transferOwnership", newOwner)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackUnfreezeAccount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd080c58.
//
// Solidity: function unfreezeAccount(address[] addresses) returns()
func (baseERC20 *BaseERC20) PackUnfreezeAccount(addresses []common.Address) []byte {
	enc, err := baseERC20.abi.Pack("unfreezeAccount", addresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackUnpause is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (baseERC20 *BaseERC20) PackUnpause() []byte {
	enc, err := baseERC20.abi.Pack("unpause")
	if err != nil {
		panic(err)
	}
	return enc
}

// BaseERC20AccountFrozen represents a AccountFrozen event raised by the BaseERC20 contract.
type BaseERC20AccountFrozen struct {
	Freezer common.Address
	Account []common.Address
	Raw     *types.Log // Blockchain specific contextual infos
}

const BaseERC20AccountFrozenEventName = "AccountFrozen"

// ContractEventName returns the user-defined event name.
func (BaseERC20AccountFrozen) ContractEventName() string {
	return BaseERC20AccountFrozenEventName
}

// UnpackAccountFrozenEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event AccountFrozen(address indexed freezer, address[] account)
func (baseERC20 *BaseERC20) UnpackAccountFrozenEvent(log *types.Log) (*BaseERC20AccountFrozen, error) {
	event := "AccountFrozen"
	if log.Topics[0] != baseERC20.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(BaseERC20AccountFrozen)
	if len(log.Data) > 0 {
		if err := baseERC20.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseERC20.abi.Events[event].Inputs {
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

// BaseERC20AccountUnfrozen represents a AccountUnfrozen event raised by the BaseERC20 contract.
type BaseERC20AccountUnfrozen struct {
	Unfreezer common.Address
	Account   []common.Address
	Raw       *types.Log // Blockchain specific contextual infos
}

const BaseERC20AccountUnfrozenEventName = "AccountUnfrozen"

// ContractEventName returns the user-defined event name.
func (BaseERC20AccountUnfrozen) ContractEventName() string {
	return BaseERC20AccountUnfrozenEventName
}

// UnpackAccountUnfrozenEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event AccountUnfrozen(address indexed unfreezer, address[] account)
func (baseERC20 *BaseERC20) UnpackAccountUnfrozenEvent(log *types.Log) (*BaseERC20AccountUnfrozen, error) {
	event := "AccountUnfrozen"
	if log.Topics[0] != baseERC20.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(BaseERC20AccountUnfrozen)
	if len(log.Data) > 0 {
		if err := baseERC20.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseERC20.abi.Events[event].Inputs {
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

// BaseERC20Approval represents a Approval event raised by the BaseERC20 contract.
type BaseERC20Approval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const BaseERC20ApprovalEventName = "Approval"

// ContractEventName returns the user-defined event name.
func (BaseERC20Approval) ContractEventName() string {
	return BaseERC20ApprovalEventName
}

// UnpackApprovalEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (baseERC20 *BaseERC20) UnpackApprovalEvent(log *types.Log) (*BaseERC20Approval, error) {
	event := "Approval"
	if log.Topics[0] != baseERC20.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(BaseERC20Approval)
	if len(log.Data) > 0 {
		if err := baseERC20.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseERC20.abi.Events[event].Inputs {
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

// BaseERC20EIP712DomainChanged represents a EIP712DomainChanged event raised by the BaseERC20 contract.
type BaseERC20EIP712DomainChanged struct {
	Raw *types.Log // Blockchain specific contextual infos
}

const BaseERC20EIP712DomainChangedEventName = "EIP712DomainChanged"

// ContractEventName returns the user-defined event name.
func (BaseERC20EIP712DomainChanged) ContractEventName() string {
	return BaseERC20EIP712DomainChangedEventName
}

// UnpackEIP712DomainChangedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EIP712DomainChanged()
func (baseERC20 *BaseERC20) UnpackEIP712DomainChangedEvent(log *types.Log) (*BaseERC20EIP712DomainChanged, error) {
	event := "EIP712DomainChanged"
	if log.Topics[0] != baseERC20.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(BaseERC20EIP712DomainChanged)
	if len(log.Data) > 0 {
		if err := baseERC20.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseERC20.abi.Events[event].Inputs {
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

// BaseERC20Metadata represents a Metadata event raised by the BaseERC20 contract.
type BaseERC20Metadata struct {
	Metadata string
	Raw      *types.Log // Blockchain specific contextual infos
}

const BaseERC20MetadataEventName = "Metadata"

// ContractEventName returns the user-defined event name.
func (BaseERC20Metadata) ContractEventName() string {
	return BaseERC20MetadataEventName
}

// UnpackMetadataEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Metadata(string metadata)
func (baseERC20 *BaseERC20) UnpackMetadataEvent(log *types.Log) (*BaseERC20Metadata, error) {
	event := "Metadata"
	if log.Topics[0] != baseERC20.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(BaseERC20Metadata)
	if len(log.Data) > 0 {
		if err := baseERC20.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseERC20.abi.Events[event].Inputs {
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

// BaseERC20OwnershipTransferred represents a OwnershipTransferred event raised by the BaseERC20 contract.
type BaseERC20OwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           *types.Log // Blockchain specific contextual infos
}

const BaseERC20OwnershipTransferredEventName = "OwnershipTransferred"

// ContractEventName returns the user-defined event name.
func (BaseERC20OwnershipTransferred) ContractEventName() string {
	return BaseERC20OwnershipTransferredEventName
}

// UnpackOwnershipTransferredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (baseERC20 *BaseERC20) UnpackOwnershipTransferredEvent(log *types.Log) (*BaseERC20OwnershipTransferred, error) {
	event := "OwnershipTransferred"
	if log.Topics[0] != baseERC20.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(BaseERC20OwnershipTransferred)
	if len(log.Data) > 0 {
		if err := baseERC20.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseERC20.abi.Events[event].Inputs {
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

// BaseERC20Paused represents a Paused event raised by the BaseERC20 contract.
type BaseERC20Paused struct {
	Account common.Address
	Raw     *types.Log // Blockchain specific contextual infos
}

const BaseERC20PausedEventName = "Paused"

// ContractEventName returns the user-defined event name.
func (BaseERC20Paused) ContractEventName() string {
	return BaseERC20PausedEventName
}

// UnpackPausedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Paused(address account)
func (baseERC20 *BaseERC20) UnpackPausedEvent(log *types.Log) (*BaseERC20Paused, error) {
	event := "Paused"
	if log.Topics[0] != baseERC20.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(BaseERC20Paused)
	if len(log.Data) > 0 {
		if err := baseERC20.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseERC20.abi.Events[event].Inputs {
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

// BaseERC20Transfer represents a Transfer event raised by the BaseERC20 contract.
type BaseERC20Transfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   *types.Log // Blockchain specific contextual infos
}

const BaseERC20TransferEventName = "Transfer"

// ContractEventName returns the user-defined event name.
func (BaseERC20Transfer) ContractEventName() string {
	return BaseERC20TransferEventName
}

// UnpackTransferEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (baseERC20 *BaseERC20) UnpackTransferEvent(log *types.Log) (*BaseERC20Transfer, error) {
	event := "Transfer"
	if log.Topics[0] != baseERC20.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(BaseERC20Transfer)
	if len(log.Data) > 0 {
		if err := baseERC20.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseERC20.abi.Events[event].Inputs {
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

// BaseERC20Unpaused represents a Unpaused event raised by the BaseERC20 contract.
type BaseERC20Unpaused struct {
	Account common.Address
	Raw     *types.Log // Blockchain specific contextual infos
}

const BaseERC20UnpausedEventName = "Unpaused"

// ContractEventName returns the user-defined event name.
func (BaseERC20Unpaused) ContractEventName() string {
	return BaseERC20UnpausedEventName
}

// UnpackUnpausedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Unpaused(address account)
func (baseERC20 *BaseERC20) UnpackUnpausedEvent(log *types.Log) (*BaseERC20Unpaused, error) {
	event := "Unpaused"
	if log.Topics[0] != baseERC20.abi.Events[event].ID {
		return nil, errors.New("event signature mismatch")
	}
	out := new(BaseERC20Unpaused)
	if len(log.Data) > 0 {
		if err := baseERC20.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range baseERC20.abi.Events[event].Inputs {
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
func (baseERC20 *BaseERC20) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["AddressEmptyCode"].ID.Bytes()[:4]) {
		return baseERC20.UnpackAddressEmptyCodeError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ECDSAInvalidSignature"].ID.Bytes()[:4]) {
		return baseERC20.UnpackECDSAInvalidSignatureError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ECDSAInvalidSignatureLength"].ID.Bytes()[:4]) {
		return baseERC20.UnpackECDSAInvalidSignatureLengthError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ECDSAInvalidSignatureS"].ID.Bytes()[:4]) {
		return baseERC20.UnpackECDSAInvalidSignatureSError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ERC20InsufficientAllowance"].ID.Bytes()[:4]) {
		return baseERC20.UnpackERC20InsufficientAllowanceError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ERC20InsufficientBalance"].ID.Bytes()[:4]) {
		return baseERC20.UnpackERC20InsufficientBalanceError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ERC20InvalidApprover"].ID.Bytes()[:4]) {
		return baseERC20.UnpackERC20InvalidApproverError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ERC20InvalidReceiver"].ID.Bytes()[:4]) {
		return baseERC20.UnpackERC20InvalidReceiverError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ERC20InvalidSender"].ID.Bytes()[:4]) {
		return baseERC20.UnpackERC20InvalidSenderError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ERC20InvalidSpender"].ID.Bytes()[:4]) {
		return baseERC20.UnpackERC20InvalidSpenderError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ERC2612ExpiredSignature"].ID.Bytes()[:4]) {
		return baseERC20.UnpackERC2612ExpiredSignatureError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ERC2612InvalidSigner"].ID.Bytes()[:4]) {
		return baseERC20.UnpackERC2612InvalidSignerError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["EnforcedPause"].ID.Bytes()[:4]) {
		return baseERC20.UnpackEnforcedPauseError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["ExpectedPause"].ID.Bytes()[:4]) {
		return baseERC20.UnpackExpectedPauseError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["FailedCall"].ID.Bytes()[:4]) {
		return baseERC20.UnpackFailedCallError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["InvalidAccountNonce"].ID.Bytes()[:4]) {
		return baseERC20.UnpackInvalidAccountNonceError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["InvalidShortString"].ID.Bytes()[:4]) {
		return baseERC20.UnpackInvalidShortStringError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["OwnableInvalidOwner"].ID.Bytes()[:4]) {
		return baseERC20.UnpackOwnableInvalidOwnerError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["OwnableUnauthorizedAccount"].ID.Bytes()[:4]) {
		return baseERC20.UnpackOwnableUnauthorizedAccountError(raw[4:])
	}
	if bytes.Equal(raw[:4], baseERC20.abi.Errors["StringTooLong"].ID.Bytes()[:4]) {
		return baseERC20.UnpackStringTooLongError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// BaseERC20AddressEmptyCode represents a AddressEmptyCode error raised by the BaseERC20 contract.
type BaseERC20AddressEmptyCode struct {
	Target common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error AddressEmptyCode(address target)
func BaseERC20AddressEmptyCodeErrorID() common.Hash {
	return common.HexToHash("0x9996b315c842ff135b8fc4a08ad5df1c344efbc03d2687aecc0678050d2aac89")
}

// UnpackAddressEmptyCodeError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error AddressEmptyCode(address target)
func (baseERC20 *BaseERC20) UnpackAddressEmptyCodeError(raw []byte) (*BaseERC20AddressEmptyCode, error) {
	out := new(BaseERC20AddressEmptyCode)
	if err := baseERC20.abi.UnpackIntoInterface(out, "AddressEmptyCode", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ECDSAInvalidSignature represents a ECDSAInvalidSignature error raised by the BaseERC20 contract.
type BaseERC20ECDSAInvalidSignature struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ECDSAInvalidSignature()
func BaseERC20ECDSAInvalidSignatureErrorID() common.Hash {
	return common.HexToHash("0xf645eedf0193584640b6b90cb9477e4c95b98636c148a891d4c0a146dc46e75a")
}

// UnpackECDSAInvalidSignatureError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ECDSAInvalidSignature()
func (baseERC20 *BaseERC20) UnpackECDSAInvalidSignatureError(raw []byte) (*BaseERC20ECDSAInvalidSignature, error) {
	out := new(BaseERC20ECDSAInvalidSignature)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ECDSAInvalidSignature", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ECDSAInvalidSignatureLength represents a ECDSAInvalidSignatureLength error raised by the BaseERC20 contract.
type BaseERC20ECDSAInvalidSignatureLength struct {
	Length *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ECDSAInvalidSignatureLength(uint256 length)
func BaseERC20ECDSAInvalidSignatureLengthErrorID() common.Hash {
	return common.HexToHash("0xfce698f7e8e5342cd615f641317bc45fe7e1e4a8b0a14dd1383ff8dc9c41917f")
}

// UnpackECDSAInvalidSignatureLengthError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ECDSAInvalidSignatureLength(uint256 length)
func (baseERC20 *BaseERC20) UnpackECDSAInvalidSignatureLengthError(raw []byte) (*BaseERC20ECDSAInvalidSignatureLength, error) {
	out := new(BaseERC20ECDSAInvalidSignatureLength)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ECDSAInvalidSignatureLength", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ECDSAInvalidSignatureS represents a ECDSAInvalidSignatureS error raised by the BaseERC20 contract.
type BaseERC20ECDSAInvalidSignatureS struct {
	S [32]byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ECDSAInvalidSignatureS(bytes32 s)
func BaseERC20ECDSAInvalidSignatureSErrorID() common.Hash {
	return common.HexToHash("0xd78bce0cccb935155ed6428d1c13e50b7f3550fd2b66b9fe266006fea4a5e1eb")
}

// UnpackECDSAInvalidSignatureSError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ECDSAInvalidSignatureS(bytes32 s)
func (baseERC20 *BaseERC20) UnpackECDSAInvalidSignatureSError(raw []byte) (*BaseERC20ECDSAInvalidSignatureS, error) {
	out := new(BaseERC20ECDSAInvalidSignatureS)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ECDSAInvalidSignatureS", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ERC20InsufficientAllowance represents a ERC20InsufficientAllowance error raised by the BaseERC20 contract.
type BaseERC20ERC20InsufficientAllowance struct {
	Spender   common.Address
	Allowance *big.Int
	Needed    *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InsufficientAllowance(address spender, uint256 allowance, uint256 needed)
func BaseERC20ERC20InsufficientAllowanceErrorID() common.Hash {
	return common.HexToHash("0xfb8f41b23e99d2101d86da76cdfa87dd51c82ed07d3cb62cbc473e469dbc75c3")
}

// UnpackERC20InsufficientAllowanceError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InsufficientAllowance(address spender, uint256 allowance, uint256 needed)
func (baseERC20 *BaseERC20) UnpackERC20InsufficientAllowanceError(raw []byte) (*BaseERC20ERC20InsufficientAllowance, error) {
	out := new(BaseERC20ERC20InsufficientAllowance)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ERC20InsufficientAllowance", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ERC20InsufficientBalance represents a ERC20InsufficientBalance error raised by the BaseERC20 contract.
type BaseERC20ERC20InsufficientBalance struct {
	Sender  common.Address
	Balance *big.Int
	Needed  *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InsufficientBalance(address sender, uint256 balance, uint256 needed)
func BaseERC20ERC20InsufficientBalanceErrorID() common.Hash {
	return common.HexToHash("0xe450d38cd8d9f7d95077d567d60ed49c7254716e6ad08fc9872816c97e0ffec6")
}

// UnpackERC20InsufficientBalanceError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InsufficientBalance(address sender, uint256 balance, uint256 needed)
func (baseERC20 *BaseERC20) UnpackERC20InsufficientBalanceError(raw []byte) (*BaseERC20ERC20InsufficientBalance, error) {
	out := new(BaseERC20ERC20InsufficientBalance)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ERC20InsufficientBalance", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ERC20InvalidApprover represents a ERC20InvalidApprover error raised by the BaseERC20 contract.
type BaseERC20ERC20InvalidApprover struct {
	Approver common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InvalidApprover(address approver)
func BaseERC20ERC20InvalidApproverErrorID() common.Hash {
	return common.HexToHash("0xe602df05cc75712490294c6c104ab7c17f4030363910a7a2626411c6d3118847")
}

// UnpackERC20InvalidApproverError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InvalidApprover(address approver)
func (baseERC20 *BaseERC20) UnpackERC20InvalidApproverError(raw []byte) (*BaseERC20ERC20InvalidApprover, error) {
	out := new(BaseERC20ERC20InvalidApprover)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ERC20InvalidApprover", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ERC20InvalidReceiver represents a ERC20InvalidReceiver error raised by the BaseERC20 contract.
type BaseERC20ERC20InvalidReceiver struct {
	Receiver common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InvalidReceiver(address receiver)
func BaseERC20ERC20InvalidReceiverErrorID() common.Hash {
	return common.HexToHash("0xec442f055133b72f3b2f9f0bb351c406b178527de2040a7d1feb4e058771f613")
}

// UnpackERC20InvalidReceiverError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InvalidReceiver(address receiver)
func (baseERC20 *BaseERC20) UnpackERC20InvalidReceiverError(raw []byte) (*BaseERC20ERC20InvalidReceiver, error) {
	out := new(BaseERC20ERC20InvalidReceiver)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ERC20InvalidReceiver", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ERC20InvalidSender represents a ERC20InvalidSender error raised by the BaseERC20 contract.
type BaseERC20ERC20InvalidSender struct {
	Sender common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InvalidSender(address sender)
func BaseERC20ERC20InvalidSenderErrorID() common.Hash {
	return common.HexToHash("0x96c6fd1edd0cd6ef7ff0ecc0facdf53148dc0048b57fe58af65755250a7a96bd")
}

// UnpackERC20InvalidSenderError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InvalidSender(address sender)
func (baseERC20 *BaseERC20) UnpackERC20InvalidSenderError(raw []byte) (*BaseERC20ERC20InvalidSender, error) {
	out := new(BaseERC20ERC20InvalidSender)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ERC20InvalidSender", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ERC20InvalidSpender represents a ERC20InvalidSpender error raised by the BaseERC20 contract.
type BaseERC20ERC20InvalidSpender struct {
	Spender common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC20InvalidSpender(address spender)
func BaseERC20ERC20InvalidSpenderErrorID() common.Hash {
	return common.HexToHash("0x94280d62c347d8d9f4d59a76ea321452406db88df38e0c9da304f58b57b373a2")
}

// UnpackERC20InvalidSpenderError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC20InvalidSpender(address spender)
func (baseERC20 *BaseERC20) UnpackERC20InvalidSpenderError(raw []byte) (*BaseERC20ERC20InvalidSpender, error) {
	out := new(BaseERC20ERC20InvalidSpender)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ERC20InvalidSpender", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ERC2612ExpiredSignature represents a ERC2612ExpiredSignature error raised by the BaseERC20 contract.
type BaseERC20ERC2612ExpiredSignature struct {
	Deadline *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC2612ExpiredSignature(uint256 deadline)
func BaseERC20ERC2612ExpiredSignatureErrorID() common.Hash {
	return common.HexToHash("0x627913023c184eaad13735d5a3d2657ae76ec9a872a70e0fc57522ef1a114d58")
}

// UnpackERC2612ExpiredSignatureError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC2612ExpiredSignature(uint256 deadline)
func (baseERC20 *BaseERC20) UnpackERC2612ExpiredSignatureError(raw []byte) (*BaseERC20ERC2612ExpiredSignature, error) {
	out := new(BaseERC20ERC2612ExpiredSignature)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ERC2612ExpiredSignature", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ERC2612InvalidSigner represents a ERC2612InvalidSigner error raised by the BaseERC20 contract.
type BaseERC20ERC2612InvalidSigner struct {
	Signer common.Address
	Owner  common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ERC2612InvalidSigner(address signer, address owner)
func BaseERC20ERC2612InvalidSignerErrorID() common.Hash {
	return common.HexToHash("0x4b800e463b323b1d856edf9dec70329a639d13874a57f5c28219ff57128756db")
}

// UnpackERC2612InvalidSignerError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ERC2612InvalidSigner(address signer, address owner)
func (baseERC20 *BaseERC20) UnpackERC2612InvalidSignerError(raw []byte) (*BaseERC20ERC2612InvalidSigner, error) {
	out := new(BaseERC20ERC2612InvalidSigner)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ERC2612InvalidSigner", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20EnforcedPause represents a EnforcedPause error raised by the BaseERC20 contract.
type BaseERC20EnforcedPause struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error EnforcedPause()
func BaseERC20EnforcedPauseErrorID() common.Hash {
	return common.HexToHash("0xd93c0665d6c96d04a8f174024fc4ddd66c250604aff22bbec808de86dd3637e3")
}

// UnpackEnforcedPauseError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error EnforcedPause()
func (baseERC20 *BaseERC20) UnpackEnforcedPauseError(raw []byte) (*BaseERC20EnforcedPause, error) {
	out := new(BaseERC20EnforcedPause)
	if err := baseERC20.abi.UnpackIntoInterface(out, "EnforcedPause", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20ExpectedPause represents a ExpectedPause error raised by the BaseERC20 contract.
type BaseERC20ExpectedPause struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ExpectedPause()
func BaseERC20ExpectedPauseErrorID() common.Hash {
	return common.HexToHash("0x8dfc202bcfe9a735b559bee70674422512bc5c30f687046ae8778315fb81da44")
}

// UnpackExpectedPauseError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ExpectedPause()
func (baseERC20 *BaseERC20) UnpackExpectedPauseError(raw []byte) (*BaseERC20ExpectedPause, error) {
	out := new(BaseERC20ExpectedPause)
	if err := baseERC20.abi.UnpackIntoInterface(out, "ExpectedPause", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20FailedCall represents a FailedCall error raised by the BaseERC20 contract.
type BaseERC20FailedCall struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error FailedCall()
func BaseERC20FailedCallErrorID() common.Hash {
	return common.HexToHash("0xd6bda27508c0fb6d8a39b4b122878dab26f731a7d4e4abe711dd3731899052a4")
}

// UnpackFailedCallError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error FailedCall()
func (baseERC20 *BaseERC20) UnpackFailedCallError(raw []byte) (*BaseERC20FailedCall, error) {
	out := new(BaseERC20FailedCall)
	if err := baseERC20.abi.UnpackIntoInterface(out, "FailedCall", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20InvalidAccountNonce represents a InvalidAccountNonce error raised by the BaseERC20 contract.
type BaseERC20InvalidAccountNonce struct {
	Account      common.Address
	CurrentNonce *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidAccountNonce(address account, uint256 currentNonce)
func BaseERC20InvalidAccountNonceErrorID() common.Hash {
	return common.HexToHash("0x752d88c0de02638abf10e8e31861e4c68dc1f3a1e7d840e580683f2c282bfc7a")
}

// UnpackInvalidAccountNonceError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidAccountNonce(address account, uint256 currentNonce)
func (baseERC20 *BaseERC20) UnpackInvalidAccountNonceError(raw []byte) (*BaseERC20InvalidAccountNonce, error) {
	out := new(BaseERC20InvalidAccountNonce)
	if err := baseERC20.abi.UnpackIntoInterface(out, "InvalidAccountNonce", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20InvalidShortString represents a InvalidShortString error raised by the BaseERC20 contract.
type BaseERC20InvalidShortString struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error InvalidShortString()
func BaseERC20InvalidShortStringErrorID() common.Hash {
	return common.HexToHash("0xb3512b0c6163e5f0bafab72bb631b9d58cd7a731b082f910338aa21c83d5c274")
}

// UnpackInvalidShortStringError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error InvalidShortString()
func (baseERC20 *BaseERC20) UnpackInvalidShortStringError(raw []byte) (*BaseERC20InvalidShortString, error) {
	out := new(BaseERC20InvalidShortString)
	if err := baseERC20.abi.UnpackIntoInterface(out, "InvalidShortString", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20OwnableInvalidOwner represents a OwnableInvalidOwner error raised by the BaseERC20 contract.
type BaseERC20OwnableInvalidOwner struct {
	Owner common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OwnableInvalidOwner(address owner)
func BaseERC20OwnableInvalidOwnerErrorID() common.Hash {
	return common.HexToHash("0x1e4fbdf7f3ef8bcaa855599e3abf48b232380f183f08f6f813d9ffa5bd585188")
}

// UnpackOwnableInvalidOwnerError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OwnableInvalidOwner(address owner)
func (baseERC20 *BaseERC20) UnpackOwnableInvalidOwnerError(raw []byte) (*BaseERC20OwnableInvalidOwner, error) {
	out := new(BaseERC20OwnableInvalidOwner)
	if err := baseERC20.abi.UnpackIntoInterface(out, "OwnableInvalidOwner", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20OwnableUnauthorizedAccount represents a OwnableUnauthorizedAccount error raised by the BaseERC20 contract.
type BaseERC20OwnableUnauthorizedAccount struct {
	Account common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OwnableUnauthorizedAccount(address account)
func BaseERC20OwnableUnauthorizedAccountErrorID() common.Hash {
	return common.HexToHash("0x118cdaa7a341953d1887a2245fd6665d741c67c8c50581daa59e1d03373fa188")
}

// UnpackOwnableUnauthorizedAccountError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OwnableUnauthorizedAccount(address account)
func (baseERC20 *BaseERC20) UnpackOwnableUnauthorizedAccountError(raw []byte) (*BaseERC20OwnableUnauthorizedAccount, error) {
	out := new(BaseERC20OwnableUnauthorizedAccount)
	if err := baseERC20.abi.UnpackIntoInterface(out, "OwnableUnauthorizedAccount", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// BaseERC20StringTooLong represents a StringTooLong error raised by the BaseERC20 contract.
type BaseERC20StringTooLong struct {
	Str string
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error StringTooLong(string str)
func BaseERC20StringTooLongErrorID() common.Hash {
	return common.HexToHash("0x305a27a93f8e33b7392df0a0f91d6fc63847395853c45991eec52dbf24d72381")
}

// UnpackStringTooLongError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error StringTooLong(string str)
func (baseERC20 *BaseERC20) UnpackStringTooLongError(raw []byte) (*BaseERC20StringTooLong, error) {
	out := new(BaseERC20StringTooLong)
	if err := baseERC20.abi.UnpackIntoInterface(out, "StringTooLong", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// UnpackEvent unpacks event log based on topic0.
func (baseERC20 *BaseERC20) UnpackEvent(log *types.Log) (interface {
	ContractEventName() string
	Topic0() common.Hash
}, error) {
	var mismatch = errors.New("event signature mismatch")
	if len(log.Topics) == 0 {
		return nil, mismatch
	}
	topic0 := log.Topics[0]
	if topic0 == baseERC20.abi.Events["AccountFrozen"].ID {
		return baseERC20.UnpackAccountFrozenEvent(log)
	}
	if topic0 == baseERC20.abi.Events["AccountUnfrozen"].ID {
		return baseERC20.UnpackAccountUnfrozenEvent(log)
	}
	if topic0 == baseERC20.abi.Events["Approval"].ID {
		return baseERC20.UnpackApprovalEvent(log)
	}
	if topic0 == baseERC20.abi.Events["EIP712DomainChanged"].ID {
		return baseERC20.UnpackEIP712DomainChangedEvent(log)
	}
	if topic0 == baseERC20.abi.Events["Metadata"].ID {
		return baseERC20.UnpackMetadataEvent(log)
	}
	if topic0 == baseERC20.abi.Events["OwnershipTransferred"].ID {
		return baseERC20.UnpackOwnershipTransferredEvent(log)
	}
	if topic0 == baseERC20.abi.Events["Paused"].ID {
		return baseERC20.UnpackPausedEvent(log)
	}
	if topic0 == baseERC20.abi.Events["Transfer"].ID {
		return baseERC20.UnpackTransferEvent(log)
	}
	if topic0 == baseERC20.abi.Events["Unpaused"].ID {
		return baseERC20.UnpackUnpausedEvent(log)
	}
	return nil, mismatch
}

// BaseERC20AccountFrozenTopic0 returns the hash of the event signature.
//
// Solidity: event AccountFrozen(address freezer, address[] account)
func BaseERC20AccountFrozenTopic0() common.Hash {
	return common.HexToHash("0x82f9844213cbddb52f5d973e032f25cc16f78021403105f158a843c27c03b772")
}

// BaseERC20AccountUnfrozenTopic0 returns the hash of the event signature.
//
// Solidity: event AccountUnfrozen(address unfreezer, address[] account)
func BaseERC20AccountUnfrozenTopic0() common.Hash {
	return common.HexToHash("0x8e0af846907930e12abb2b348e565249182cc55038df9d157b919761e279156e")
}

// BaseERC20ApprovalTopic0 returns the hash of the event signature.
//
// Solidity: event Approval(address owner, address spender, uint256 value)
func BaseERC20ApprovalTopic0() common.Hash {
	return common.HexToHash("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925")
}

// BaseERC20EIP712DomainChangedTopic0 returns the hash of the event signature.
//
// Solidity: event EIP712DomainChanged()
func BaseERC20EIP712DomainChangedTopic0() common.Hash {
	return common.HexToHash("0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31")
}

// BaseERC20MetadataTopic0 returns the hash of the event signature.
//
// Solidity: event Metadata(string metadata)
func BaseERC20MetadataTopic0() common.Hash {
	return common.HexToHash("0x5173fe747f9f833408c20ff43d716a3c7f95076b22042fa160c88a1a05458dc4")
}

// BaseERC20OwnershipTransferredTopic0 returns the hash of the event signature.
//
// Solidity: event OwnershipTransferred(address previousOwner, address newOwner)
func BaseERC20OwnershipTransferredTopic0() common.Hash {
	return common.HexToHash("0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0")
}

// BaseERC20PausedTopic0 returns the hash of the event signature.
//
// Solidity: event Paused(address account)
func BaseERC20PausedTopic0() common.Hash {
	return common.HexToHash("0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258")
}

// BaseERC20TransferTopic0 returns the hash of the event signature.
//
// Solidity: event Transfer(address from, address to, uint256 value)
func BaseERC20TransferTopic0() common.Hash {
	return common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
}

// BaseERC20UnpausedTopic0 returns the hash of the event signature.
//
// Solidity: event Unpaused(address account)
func BaseERC20UnpausedTopic0() common.Hash {
	return common.HexToHash("0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa")
}

// DOMAINSEPARATORMethodID returns the method ID for DOMAIN_SEPARATOR (0x3644e515).
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (baseERC20 *BaseERC20) DOMAINSEPARATORMethodID() [4]byte {
	return [4]byte{0x36, 0x44, 0xe5, 0x15}
}

// AllowanceMethodID returns the method ID for allowance (0xdd62ed3e).
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (baseERC20 *BaseERC20) AllowanceMethodID() [4]byte {
	return [4]byte{0xdd, 0x62, 0xed, 0x3e}
}

// ApproveMethodID returns the method ID for approve (0x095ea7b3).
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (baseERC20 *BaseERC20) ApproveMethodID() [4]byte {
	return [4]byte{0x09, 0x5e, 0xa7, 0xb3}
}

// BalanceOfMethodID returns the method ID for balanceOf (0x70a08231).
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (baseERC20 *BaseERC20) BalanceOfMethodID() [4]byte {
	return [4]byte{0x70, 0xa0, 0x82, 0x31}
}

// BurnMethodID returns the method ID for burn (0x42966c68).
//
// Solidity: function burn(uint256 amount) returns()
func (baseERC20 *BaseERC20) BurnMethodID() [4]byte {
	return [4]byte{0x42, 0x96, 0x6c, 0x68}
}

// DecimalsMethodID returns the method ID for decimals (0x313ce567).
//
// Solidity: function decimals() view returns(uint8)
func (baseERC20 *BaseERC20) DecimalsMethodID() [4]byte {
	return [4]byte{0x31, 0x3c, 0xe5, 0x67}
}

// BaseERC20Eip712DomainMethodID returns the method ID for eip712Domain (0x84b0196e).
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (baseERC20 *BaseERC20) BaseERC20Eip712DomainMethodID() [4]byte {
	return [4]byte{0x84, 0xb0, 0x19, 0x6e}
}

// FreezeAccountMethodID returns the method ID for freezeAccount (0x536d2277).
//
// Solidity: function freezeAccount(address[] addresses) returns()
func (baseERC20 *BaseERC20) FreezeAccountMethodID() [4]byte {
	return [4]byte{0x53, 0x6d, 0x22, 0x77}
}

// IsFrozenMethodID returns the method ID for isFrozen (0xe5839836).
//
// Solidity: function isFrozen(address account) view returns(bool)
func (baseERC20 *BaseERC20) IsFrozenMethodID() [4]byte {
	return [4]byte{0xe5, 0x83, 0x98, 0x36}
}

// MintMethodID returns the method ID for mint (0x40c10f19).
//
// Solidity: function mint(address to, uint256 amount) returns()
func (baseERC20 *BaseERC20) MintMethodID() [4]byte {
	return [4]byte{0x40, 0xc1, 0x0f, 0x19}
}

// MulticallMethodID returns the method ID for multicall (0xac9650d8).
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (baseERC20 *BaseERC20) MulticallMethodID() [4]byte {
	return [4]byte{0xac, 0x96, 0x50, 0xd8}
}

// NameMethodID returns the method ID for name (0x06fdde03).
//
// Solidity: function name() view returns(string)
func (baseERC20 *BaseERC20) NameMethodID() [4]byte {
	return [4]byte{0x06, 0xfd, 0xde, 0x03}
}

// NoncesMethodID returns the method ID for nonces (0x7ecebe00).
//
// Solidity: function nonces(address owner) view returns(uint256)
func (baseERC20 *BaseERC20) NoncesMethodID() [4]byte {
	return [4]byte{0x7e, 0xce, 0xbe, 0x00}
}

// OwnerMethodID returns the method ID for owner (0x8da5cb5b).
//
// Solidity: function owner() view returns(address)
func (baseERC20 *BaseERC20) OwnerMethodID() [4]byte {
	return [4]byte{0x8d, 0xa5, 0xcb, 0x5b}
}

// PauseMethodID returns the method ID for pause (0x8456cb59).
//
// Solidity: function pause() returns()
func (baseERC20 *BaseERC20) PauseMethodID() [4]byte {
	return [4]byte{0x84, 0x56, 0xcb, 0x59}
}

// PausedMethodID returns the method ID for paused (0x5c975abb).
//
// Solidity: function paused() view returns(bool)
func (baseERC20 *BaseERC20) PausedMethodID() [4]byte {
	return [4]byte{0x5c, 0x97, 0x5a, 0xbb}
}

// PermitMethodID returns the method ID for permit (0xd505accf).
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (baseERC20 *BaseERC20) PermitMethodID() [4]byte {
	return [4]byte{0xd5, 0x05, 0xac, 0xcf}
}

// RenounceOwnershipMethodID returns the method ID for renounceOwnership (0x715018a6).
//
// Solidity: function renounceOwnership() returns()
func (baseERC20 *BaseERC20) RenounceOwnershipMethodID() [4]byte {
	return [4]byte{0x71, 0x50, 0x18, 0xa6}
}

// SetMetadataMethodID returns the method ID for setMetadata (0xa49a1e7d).
//
// Solidity: function setMetadata(string metadata_) returns()
func (baseERC20 *BaseERC20) SetMetadataMethodID() [4]byte {
	return [4]byte{0xa4, 0x9a, 0x1e, 0x7d}
}

// SymbolMethodID returns the method ID for symbol (0x95d89b41).
//
// Solidity: function symbol() view returns(string)
func (baseERC20 *BaseERC20) SymbolMethodID() [4]byte {
	return [4]byte{0x95, 0xd8, 0x9b, 0x41}
}

// TotalSupplyMethodID returns the method ID for totalSupply (0x18160ddd).
//
// Solidity: function totalSupply() view returns(uint256)
func (baseERC20 *BaseERC20) TotalSupplyMethodID() [4]byte {
	return [4]byte{0x18, 0x16, 0x0d, 0xdd}
}

// TransferMethodID returns the method ID for transfer (0xa9059cbb).
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (baseERC20 *BaseERC20) TransferMethodID() [4]byte {
	return [4]byte{0xa9, 0x05, 0x9c, 0xbb}
}

// TransferFromMethodID returns the method ID for transferFrom (0x23b872dd).
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (baseERC20 *BaseERC20) TransferFromMethodID() [4]byte {
	return [4]byte{0x23, 0xb8, 0x72, 0xdd}
}

// TransferOwnershipMethodID returns the method ID for transferOwnership (0xf2fde38b).
//
// Solidity: function transferOwnership(address newOwner) returns()
func (baseERC20 *BaseERC20) TransferOwnershipMethodID() [4]byte {
	return [4]byte{0xf2, 0xfd, 0xe3, 0x8b}
}

// UnfreezeAccountMethodID returns the method ID for unfreezeAccount (0xfd080c58).
//
// Solidity: function unfreezeAccount(address[] addresses) returns()
func (baseERC20 *BaseERC20) UnfreezeAccountMethodID() [4]byte {
	return [4]byte{0xfd, 0x08, 0x0c, 0x58}
}

// UnpauseMethodID returns the method ID for unpause (0x3f4ba83a).
//
// Solidity: function unpause() returns()
func (baseERC20 *BaseERC20) UnpauseMethodID() [4]byte {
	return [4]byte{0x3f, 0x4b, 0xa8, 0x3a}
}

// UnpackInputDOMAINSEPARATOR unpacks the input data for the DOMAIN_SEPARATOR method.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (baseERC20 *BaseERC20) UnpackInputDOMAINSEPARATOR(callData []byte) error {
	method, ok := baseERC20.abi.Methods["DOMAIN_SEPARATOR"]
	if !ok {
		return errors.New("method 'DOMAIN_SEPARATOR' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputAllowance unpacks the input data for the allowance method.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (baseERC20 *BaseERC20) UnpackInputAllowance(callData []byte) (owner common.Address, spender common.Address, err error) {
	method, ok := baseERC20.abi.Methods["allowance"]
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
func (baseERC20 *BaseERC20) UnpackInputApprove(callData []byte) (spender common.Address, value *big.Int, err error) {
	method, ok := baseERC20.abi.Methods["approve"]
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
func (baseERC20 *BaseERC20) UnpackInputBalanceOf(callData []byte) (account common.Address, err error) {
	method, ok := baseERC20.abi.Methods["balanceOf"]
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

// UnpackInputBurn unpacks the input data for the burn method.
//
// Solidity: function burn(uint256 amount) returns()
func (baseERC20 *BaseERC20) UnpackInputBurn(callData []byte) (amount *big.Int, err error) {
	method, ok := baseERC20.abi.Methods["burn"]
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

// UnpackInputDecimals unpacks the input data for the decimals method.
//
// Solidity: function decimals() view returns(uint8)
func (baseERC20 *BaseERC20) UnpackInputDecimals(callData []byte) error {
	method, ok := baseERC20.abi.Methods["decimals"]
	if !ok {
		return errors.New("method 'decimals' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputBaseERC20Eip712Domain unpacks the input data for the eip712Domain method.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (baseERC20 *BaseERC20) UnpackInputBaseERC20Eip712Domain(callData []byte) error {
	method, ok := baseERC20.abi.Methods["eip712Domain"]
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
func (baseERC20 *BaseERC20) UnpackInputFreezeAccount(callData []byte) (addresses []common.Address, err error) {
	method, ok := baseERC20.abi.Methods["freezeAccount"]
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

// UnpackInputIsFrozen unpacks the input data for the isFrozen method.
//
// Solidity: function isFrozen(address account) view returns(bool)
func (baseERC20 *BaseERC20) UnpackInputIsFrozen(callData []byte) (account common.Address, err error) {
	method, ok := baseERC20.abi.Methods["isFrozen"]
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

// UnpackInputMint unpacks the input data for the mint method.
//
// Solidity: function mint(address to, uint256 amount) returns()
func (baseERC20 *BaseERC20) UnpackInputMint(callData []byte) (to common.Address, amount *big.Int, err error) {
	method, ok := baseERC20.abi.Methods["mint"]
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
func (baseERC20 *BaseERC20) UnpackInputMulticall(callData []byte) (data [][]byte, err error) {
	method, ok := baseERC20.abi.Methods["multicall"]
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
func (baseERC20 *BaseERC20) UnpackInputName(callData []byte) error {
	method, ok := baseERC20.abi.Methods["name"]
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
// Solidity: function nonces(address owner) view returns(uint256)
func (baseERC20 *BaseERC20) UnpackInputNonces(callData []byte) (owner common.Address, err error) {
	method, ok := baseERC20.abi.Methods["nonces"]
	if !ok {
		return common.Address{}, errors.New("method 'nonces' not found")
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
func (baseERC20 *BaseERC20) UnpackInputOwner(callData []byte) error {
	method, ok := baseERC20.abi.Methods["owner"]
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
func (baseERC20 *BaseERC20) UnpackInputPause(callData []byte) error {
	method, ok := baseERC20.abi.Methods["pause"]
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
func (baseERC20 *BaseERC20) UnpackInputPaused(callData []byte) error {
	method, ok := baseERC20.abi.Methods["paused"]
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
func (baseERC20 *BaseERC20) UnpackInputPermit(callData []byte) (owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte, err error) {
	method, ok := baseERC20.abi.Methods["permit"]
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
	r = abi.ConvertType(arguments[5], new([32]byte)).([32]byte)
	s = abi.ConvertType(arguments[6], new([32]byte)).([32]byte)
	return owner, spender, value, deadline, v, r, s, nil
}

// UnpackInputRenounceOwnership unpacks the input data for the renounceOwnership method.
//
// Solidity: function renounceOwnership() returns()
func (baseERC20 *BaseERC20) UnpackInputRenounceOwnership(callData []byte) error {
	method, ok := baseERC20.abi.Methods["renounceOwnership"]
	if !ok {
		return errors.New("method 'renounceOwnership' not found")
	}
	if len(callData) < 4 || !bytes.Equal(callData[:4], method.ID[:4]) {
		return errors.New("method signature mismatch")
	}
	return nil
}

// UnpackInputSetMetadata unpacks the input data for the setMetadata method.
//
// Solidity: function setMetadata(string metadata_) returns()
func (baseERC20 *BaseERC20) UnpackInputSetMetadata(callData []byte) (metadata string, err error) {
	method, ok := baseERC20.abi.Methods["setMetadata"]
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
func (baseERC20 *BaseERC20) UnpackInputSymbol(callData []byte) error {
	method, ok := baseERC20.abi.Methods["symbol"]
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
func (baseERC20 *BaseERC20) UnpackInputTotalSupply(callData []byte) error {
	method, ok := baseERC20.abi.Methods["totalSupply"]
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
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (baseERC20 *BaseERC20) UnpackInputTransfer(callData []byte) (to common.Address, value *big.Int, err error) {
	method, ok := baseERC20.abi.Methods["transfer"]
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
	value = abi.ConvertType(arguments[1], new(big.Int)).(*big.Int)
	return to, value, nil
}

// UnpackInputTransferFrom unpacks the input data for the transferFrom method.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (baseERC20 *BaseERC20) UnpackInputTransferFrom(callData []byte) (from common.Address, to common.Address, amount *big.Int, err error) {
	method, ok := baseERC20.abi.Methods["transferFrom"]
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
func (baseERC20 *BaseERC20) UnpackInputTransferOwnership(callData []byte) (newOwner common.Address, err error) {
	method, ok := baseERC20.abi.Methods["transferOwnership"]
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
func (baseERC20 *BaseERC20) UnpackInputUnfreezeAccount(callData []byte) (addresses []common.Address, err error) {
	method, ok := baseERC20.abi.Methods["unfreezeAccount"]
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
func (baseERC20 *BaseERC20) UnpackInputUnpause(callData []byte) error {
	method, ok := baseERC20.abi.Methods["unpause"]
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
func (BaseERC20AccountFrozen) Topic0() common.Hash {
	return common.HexToHash("0x82f9844213cbddb52f5d973e032f25cc16f78021403105f158a843c27c03b772")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event AccountUnfrozen(address unfreezer, address[] account)
func (BaseERC20AccountUnfrozen) Topic0() common.Hash {
	return common.HexToHash("0x8e0af846907930e12abb2b348e565249182cc55038df9d157b919761e279156e")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event Approval(address owner, address spender, uint256 value)
func (BaseERC20Approval) Topic0() common.Hash {
	return common.HexToHash("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event EIP712DomainChanged()
func (BaseERC20EIP712DomainChanged) Topic0() common.Hash {
	return common.HexToHash("0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event Metadata(string metadata)
func (BaseERC20Metadata) Topic0() common.Hash {
	return common.HexToHash("0x5173fe747f9f833408c20ff43d716a3c7f95076b22042fa160c88a1a05458dc4")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event OwnershipTransferred(address previousOwner, address newOwner)
func (BaseERC20OwnershipTransferred) Topic0() common.Hash {
	return common.HexToHash("0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event Paused(address account)
func (BaseERC20Paused) Topic0() common.Hash {
	return common.HexToHash("0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event Transfer(address from, address to, uint256 value)
func (BaseERC20Transfer) Topic0() common.Hash {
	return common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
}

// Topic0 returns the hash of the event signature.
//
// Solidity: event Unpaused(address account)
func (BaseERC20Unpaused) Topic0() common.Hash {
	return common.HexToHash("0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa")
}