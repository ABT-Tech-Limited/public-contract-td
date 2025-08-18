// This setup uses Hardhat Ignition to manage smart contract deployments.
// Learn more about it at https://hardhat.org/ignition

import { buildModule } from "@nomicfoundation/hardhat-ignition/modules";

const TokenModule = buildModule("TokenModule", (m) => {
  const deployer = m.getAccount(0);

  const name = m.getParameter<string>("name");
  const symbol = m.getParameter<string>("symbol");
  const decimals = m.getParameter<number>("decimals");
  const maxSupply = m.getParameter<bigint>("maxSupply");
  const initialSupply = m.getParameter<bigint>("initialSupply");
  const owner = m.getParameter<string>("owner");
  const metadata = m.getParameter<string>("metadata");

  // Deploy the implementation contract
  const token = m.contract(
    "Token",
    [name, symbol, decimals, maxSupply, initialSupply, owner, metadata],
    {
      from: deployer,
      value: 0n,
    }
  );

  return { token };
});

export default TokenModule;
