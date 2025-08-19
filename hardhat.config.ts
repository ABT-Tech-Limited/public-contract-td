import { HardhatUserConfig } from "hardhat/config";
import "@nomicfoundation/hardhat-toolbox";
import "dotenv/config"
import "hardhat-abi-exporter"
import '@openzeppelin/hardhat-upgrades'
import "@nomicfoundation/hardhat-ignition-ethers";

const config: HardhatUserConfig = {
  abiExporter: {
    path: "./abi",
    clear: true,
    flat: true,
  },
  etherscan: {
    apiKey: process.env.ETHERSCAN_API_KEY!!,
  },
  networks: {
    sepolia: { 
      accounts: [process.env.WALLET_DEPLOY_PRIVATE_KEY || "0x0000000000000000000000000000000000000000000000000000000000000000"],
      url: "https://ethereum-sepolia-rpc.publicnode.com",
    },
    arbitrum: {
      accounts: [process.env.WALLET_DEPLOY_PRIVATE_KEY || "0x0000000000000000000000000000000000000000000000000000000000000000"],
      url: "https://arbitrum-one-rpc.publicnode.com",
    }
  },
  mocha: {
    timeout: 200000,// 200 seconds max for running tests
  },
  ignition: {
    strategyConfig: {
    }
  },
  solidity: {
    version: "0.8.28",
    settings: {
      optimizer: {
        enabled: true,
        runs: 1337,
      },
    },
  },
};

export default config;
