.PHONY: extract-bin

include abi.mk
NETWORK := hardhat

compile:
	npx hardhat clean
	npx hardhat compile
	npx hardhat export-abi
	@make create-mapping
	@make gen-go

gen-go:
	@make genGoClean
	@make genGo FILE=./abi/Token.json TypeName=LaunchpadToken
	@make genGo FILE=./abi/TokenSubscribe.json PKG=subscribepack ONLYPACK=1 REQUIRED_BIN=1 TypeName=TokenSubscribe
	@make genGo FILE=./abi/AccessControl.json PKG=accesspack ONLYPACK=1 TypeName=AccessControl
	@make genGo FILE=./abi/BaseERC20.json ONLYPACK=1 TypeName=BaseERC20

# /////////////////////////////////////////////////////////////////////////////////////////

test-token:
	npx hardhat test --grep "Token"

test-all:
	npx hardhat test

coverage:
	npx hardhat coverage

deploy-token:
	npx hardhat ignition deploy ./ignition/modules/Token.ts \
	--parameters ./ignition/modules/parameters_token.json \
	--network $(NETWORK) $(PARAM)

# use script: npx hardhat run scripts/deploy_token.ts --network sepolia

# Usage:
# make deploy-usd PARAM=--verify
# make deploy-usd NETWORK=sepolia PARAM="--verify --deployment-id 11155111_token_usd_v1"
deploy-usd:
	npx hardhat ignition deploy ./ignition/modules/Token.ts \
	--parameters ./ignition/modules/parameters_token_usd.json \
	--network $(NETWORK) $(PARAM)

deploy-sgd:
	npx hardhat ignition deploy ./ignition/modules/Token.ts \
	--parameters ./ignition/modules/parameters_token_sgd.json \
	--network $(NETWORK) $(PARAM)

deploy-mocks:
	 npx hardhat run scripts/deploy_top10_mock_token.ts --network $(NETWORK)
# npx hardhat ignition deployments
# > chain-11155111
# npx hardhat ignition status chain-11155111
# > Deployment chain-11155111 (chainId: 11155111) was successful
# > 
# > Deployed Addresses
# > 
# > WhitelistModule#Whitelist - 0xd701e17c8b6908dE57c15de09d59644eC5699032

# verify:
# 	npx hardhat verify --network sepolia --constructor-args arg.js 0xEd7636796AA28E960E8D4380475229D178f2d7fd 
