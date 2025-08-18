import { loadFixture } from "@nomicfoundation/hardhat-toolbox/network-helpers";
import { expect } from "chai";
import { ethers } from "hardhat";
import { Token } from "../typechain-types";
import { HardhatEthersSigner } from "@nomicfoundation/hardhat-ethers/signers";

describe("Token", function () {
  // 部署合约的固定装置
  async function deployTokenFixture() {
    const [owner, minter, user1, user2, user3] = await ethers.getSigners();

    // 部署Token合约的参数
    const name = "Test Token";
    const symbol = "TEST";
    const decimals = 18;
    const maxSupply = ethers.parseUnits("1000000", decimals); // 100万代币上限
    const initialSupply = ethers.parseUnits("100000", decimals); // 10万代币初始供应量
    const metadata = "Test Token Metadata";

    // 部署Token合约
    const Token = await ethers.getContractFactory("Token");
    const token = await Token.deploy(
      name,
      symbol,
      decimals,
      maxSupply,
      initialSupply,
      owner.address,
      metadata
    );

    return {
      token,
      owner,
      minter,
      user1,
      user2,
      user3,
      name,
      symbol,
      decimals,
      maxSupply,
      initialSupply,
      metadata
    };
  }

  describe("部署", function () {
    it("应该设置正确的名称和符号", async function () {
      const { token, name, symbol } = await loadFixture(deployTokenFixture);
      expect(await token.name()).to.equal(name);
      expect(await token.symbol()).to.equal(symbol);
    });

    it("应该设置正确的小数位数", async function () {
      const { token, decimals } = await loadFixture(deployTokenFixture);
      expect(await token.decimals()).to.equal(decimals);
    });

    it("应该设置正确的上限", async function () {
      const { token, maxSupply } = await loadFixture(deployTokenFixture);
      expect(await token.cap()).to.equal(maxSupply);
    });

    it("应该设置正确的初始供应量", async function () {
      const { token, initialSupply } = await loadFixture(deployTokenFixture);
      expect(await token.initialSupply()).to.equal(initialSupply);
    });

    it("应该为所有者铸造初始供应量", async function () {
      const { token, owner, initialSupply } = await loadFixture(deployTokenFixture);
      expect(await token.balanceOf(owner.address)).to.equal(initialSupply);
      expect(await token.totalSupply()).to.equal(initialSupply);
    });

    it("应该设置正确的元数据", async function () {
      const { token, metadata } = await loadFixture(deployTokenFixture);
      expect(await token.metadata()).to.equal(metadata);
    });

    it("应该设置正确的所有者", async function () {
      const { token, owner } = await loadFixture(deployTokenFixture);
      expect(await token.owner()).to.equal(owner.address);
    });

    it("小数位数超过18时应该回退", async function () {
      const [owner] = await ethers.getSigners();
      const Token = await ethers.getContractFactory("Token");
      
      await expect(
        Token.deploy(
          "Test",
          "TEST",
          19, // 无效的小数位数
          0,
          0,
          owner.address,
          ""
        )
      ).to.be.revertedWithCustomError(Token, "InvalidDecimals");
    });

    it("零初始供应量时不应铸造代币", async function () {
      const [owner] = await ethers.getSigners();
      const Token = await ethers.getContractFactory("Token");
      
      const token = await Token.deploy(
        "Test",
        "TEST",
        18,
        0, // 无上限
        0, // 零初始供应量
        owner.address,
        ""
      );
      
      expect(await token.balanceOf(owner.address)).to.equal(0);
      expect(await token.totalSupply()).to.equal(0);
    });
  });

  describe("基本ERC20功能", function () {
    it("应该允许转账", async function () {
      const { token, owner, user1 } = await loadFixture(deployTokenFixture);
      
      const amount = ethers.parseUnits("100", 18);
      await token.transfer(user1.address, amount);
      
      expect(await token.balanceOf(user1.address)).to.equal(amount);
    });

    it("应该允许授权和transferFrom", async function () {
      const { token, owner, user1, user2 } = await loadFixture(deployTokenFixture);
      
      const amount = ethers.parseUnits("100", 18);
      
      // Owner授权user1
      await token.approve(user1.address, amount);
      expect(await token.allowance(owner.address, user1.address)).to.equal(amount);
      
      // User1从owner转账给user2
      await token.connect(user1).transferFrom(owner.address, user2.address, amount);
      
      expect(await token.balanceOf(user2.address)).to.equal(amount);
      expect(await token.allowance(owner.address, user1.address)).to.equal(0);
    });

    it("余额不足时转账应该失败", async function () {
      const { token, user1, user2 } = await loadFixture(deployTokenFixture);
      
      const amount = ethers.parseUnits("100", 18);
      
      await expect(
        token.connect(user1).transfer(user2.address, amount)
      ).to.be.revertedWithCustomError(token, "ERC20InsufficientBalance");
    });

    it("授权不足时transferFrom应该失败", async function () {
      const { token, owner, user1, user2 } = await loadFixture(deployTokenFixture);
      
      const amount = ethers.parseUnits("100", 18);
      
      await expect(
        token.connect(user1).transferFrom(owner.address, user2.address, amount)
      ).to.be.revertedWithCustomError(token, "ERC20InsufficientAllowance");
    });
  });

  describe("铸造功能", function () {
    it("具有MINT_ROLE的账户应该能够铸造代币", async function () {
      const { token, owner, minter, user1 } = await loadFixture(deployTokenFixture);
      
      // 授予minter MINT_ROLE
      const MINT_ROLE = await token.MINT_ROLE();
      await token.grantRole(MINT_ROLE, minter.address);
      
      // Minter铸造代币给user1
      const amount = ethers.parseUnits("1000", 18);
      await token.connect(minter).mint(user1.address, amount);
      
      expect(await token.balanceOf(user1.address)).to.equal(amount);
    });

    it("没有MINT_ROLE的账户不能铸造代币", async function () {
      const { token, user1, user2 } = await loadFixture(deployTokenFixture);
      
      const amount = ethers.parseUnits("1000", 18);
      const MINT_ROLE = await token.MINT_ROLE();
      
      await expect(
        token.connect(user1).mint(user2.address, amount)
      ).to.be.revertedWithCustomError(token, "AccessControlUnauthorizedAccount")
        .withArgs(user1.address, MINT_ROLE);
    });

    it("铸造超过上限时应该失败", async function () {
      const { token, owner, maxSupply } = await loadFixture(deployTokenFixture);
      
      // 授予owner MINT_ROLE
      const MINT_ROLE = await token.MINT_ROLE();
      await token.grantRole(MINT_ROLE, owner.address);
      
      // 尝试铸造超过上限的代币
      const currentSupply = await token.totalSupply();
      const overCapAmount = maxSupply - currentSupply + ethers.parseUnits("1", 18);
      
      await expect(
        token.mint(owner.address, overCapAmount)
      ).to.be.revertedWithCustomError(token, "ERC20ExceededCap");
    });

    it("铸造给冻结账户应该失败", async function () {
      const { token, owner, user1 } = await loadFixture(deployTokenFixture);
      
      // 授予owner MINT_ROLE
      const MINT_ROLE = await token.MINT_ROLE();
      await token.grantRole(MINT_ROLE, owner.address);
      
      // 冻结user1账户
      await token.freezeAccount(user1.address);
      
      const amount = ethers.parseUnits("1000", 18);
      await expect(
        token.mint(user1.address, amount)
      ).to.be.revertedWithCustomError(token, "ERC20FrozenAccount")
        .withArgs(user1.address);
    });

    it("暂停时铸造应该失败", async function () {
      const { token, owner, user1 } = await loadFixture(deployTokenFixture);
      
      // 授予owner MINT_ROLE
      const MINT_ROLE = await token.MINT_ROLE();
      await token.grantRole(MINT_ROLE, owner.address);
      
      // 暂停合约
      await token.pause();
      
      const amount = ethers.parseUnits("1000", 18);
      await expect(
        token.mint(user1.address, amount)
      ).to.be.revertedWithCustomError(token, "EnforcedPause");
    });
  });

  describe("销毁功能", function () {
    it("所有者应该能够销毁自己的代币", async function () {
      const { token, owner } = await loadFixture(deployTokenFixture);
      
      const initialBalance = await token.balanceOf(owner.address);
      const burnAmount = ethers.parseUnits("1000", 18);
      
      await token.burn(burnAmount);
      
      expect(await token.balanceOf(owner.address)).to.equal(initialBalance - burnAmount);
      expect(await token.totalSupply()).to.equal(initialBalance - burnAmount);
    });

    it("非所有者不能销毁代币", async function () {
      const { token, owner, user1 } = await loadFixture(deployTokenFixture);
      
      // 先转账给user1
      await token.transfer(user1.address, ethers.parseUnits("1000", 18));
      
      await expect(
        token.connect(user1).burn(ethers.parseUnits("100", 18))
      ).to.be.revertedWithCustomError(token, "OwnableUnauthorizedAccount")
        .withArgs(user1.address);
    });

    it("销毁超过余额的代币应该失败", async function () {
      const { token, owner } = await loadFixture(deployTokenFixture);
      
      const balance = await token.balanceOf(owner.address);
      const overBalance = balance + ethers.parseUnits("1", 18);
      
      await expect(
        token.burn(overBalance)
      ).to.be.revertedWithCustomError(token, "ERC20InsufficientBalance");
    });
  });

  describe("暂停功能", function () {
    it("所有者应该能够暂停和解除暂停", async function () {
      const { token, owner } = await loadFixture(deployTokenFixture);
      
      // 暂停
      await token.pause();
      expect(await token.paused()).to.be.true;
      
      // 解除暂停
      await token.unpause();
      expect(await token.paused()).to.be.false;
    });

    it("非所有者不能暂停或解除暂停", async function () {
      const { token, user1 } = await loadFixture(deployTokenFixture);
      
      await expect(
        token.connect(user1).pause()
      ).to.be.revertedWithCustomError(token, "OwnableUnauthorizedAccount")
        .withArgs(user1.address);
      
      // 先由所有者暂停
      await token.pause();
      
      await expect(
        token.connect(user1).unpause()
      ).to.be.revertedWithCustomError(token, "OwnableUnauthorizedAccount")
        .withArgs(user1.address);
    });

    it("暂停时转账应该失败", async function () {
      const { token, owner, user1 } = await loadFixture(deployTokenFixture);
      
      await token.pause();
      
      await expect(
        token.transfer(user1.address, ethers.parseUnits("100", 18))
      ).to.be.revertedWithCustomError(token, "EnforcedPause");
    });

    it("暂停时transferFrom应该失败", async function () {
      const { token, owner, user1, user2 } = await loadFixture(deployTokenFixture);
      
      // 先授权
      await token.approve(user1.address, ethers.parseUnits("100", 18));
      
      // 暂停
      await token.pause();
      
      await expect(
        token.connect(user1).transferFrom(owner.address, user2.address, ethers.parseUnits("100", 18))
      ).to.be.revertedWithCustomError(token, "EnforcedPause");
    });

    it("暂停时不能转移所有权", async function () {
      const { token, user1 } = await loadFixture(deployTokenFixture);
      
      await token.pause();
      
      await expect(
        token.transferOwnership(user1.address)
      ).to.be.revertedWithCustomError(token, "EnforcedPause");
    });

    it("暂停时不能放弃所有权", async function () {
      const { token } = await loadFixture(deployTokenFixture);
      
      await token.pause();
      
      await expect(
        token.renounceOwnership()
      ).to.be.revertedWithCustomError(token, "EnforcedPause");
    });
  });

  describe("冻结账户功能", function () {
    it("所有者应该能够冻结和解冻账户", async function () {
      const { token, owner, user1 } = await loadFixture(deployTokenFixture);
      
      // 冻结账户
      await token.freezeAccount(user1.address);
      expect(await token.isFrozen(user1.address)).to.be.true;
      
      // 验证事件
      await expect(token.freezeAccount(user1.address))
        .to.emit(token, "AccountFrozen")
        .withArgs(user1.address, owner.address);
      
      // 解冻账户
      await token.unfreezeAccount(user1.address);
      expect(await token.isFrozen(user1.address)).to.be.false;
      
      // 验证事件
      await expect(token.unfreezeAccount(user1.address))
        .to.emit(token, "AccountUnfrozen")
        .withArgs(user1.address, owner.address);
    });

    it("非所有者不能冻结或解冻账户", async function () {
      const { token, user1, user2 } = await loadFixture(deployTokenFixture);
      
      await expect(
        token.connect(user1).freezeAccount(user2.address)
      ).to.be.revertedWithCustomError(token, "OwnableUnauthorizedAccount")
        .withArgs(user1.address);
      
      await expect(
        token.connect(user1).unfreezeAccount(user2.address)
      ).to.be.revertedWithCustomError(token, "OwnableUnauthorizedAccount")
        .withArgs(user1.address);
    });

    it("冻结账户不能发送代币", async function () {
      const { token, owner, user1, user2 } = await loadFixture(deployTokenFixture);
      
      // 先转账给user1
      await token.transfer(user1.address, ethers.parseUnits("1000", 18));
      
      // 冻结user1
      await token.freezeAccount(user1.address);
      
      // user1尝试转账应该失败
      await expect(
        token.connect(user1).transfer(user2.address, ethers.parseUnits("100", 18))
      ).to.be.revertedWithCustomError(token, "ERC20FrozenAccount")
        .withArgs(user1.address);
    });

    it("不能向冻结账户发送代币", async function () {
      const { token, owner, user1 } = await loadFixture(deployTokenFixture);
      
      // 冻结user1
      await token.freezeAccount(user1.address);
      
      // 向冻结账户转账应该失败
      await expect(
        token.transfer(user1.address, ethers.parseUnits("100", 18))
      ).to.be.revertedWithCustomError(token, "ERC20FrozenAccount")
        .withArgs(user1.address);
    });

    it("所有者可以强制从冻结账户转移代币", async function () {
      const { token, owner, user1, user2 } = await loadFixture(deployTokenFixture);
      
      // 先转账给user1
      const amount = ethers.parseUnits("1000", 18);
      await token.transfer(user1.address, amount);
      
      // 冻结user1
      await token.freezeAccount(user1.address);
      
      // 所有者强制从冻结账户转移代币
      const transferAmount = ethers.parseUnits("500", 18);
      await token.transferFrom(user1.address, user2.address, transferAmount);
      
      expect(await token.balanceOf(user1.address)).to.equal(amount - transferAmount);
      expect(await token.balanceOf(user2.address)).to.equal(transferAmount);
    });

    it("所有者不能强制转移到冻结账户", async function () {
      const { token, owner, user1, user2 } = await loadFixture(deployTokenFixture);
      
      // 先转账给user1
      await token.transfer(user1.address, ethers.parseUnits("1000", 18));
      
      // 冻结user2
      await token.freezeAccount(user2.address);
      
      // 所有者尝试强制转移到冻结账户应该失败
      await expect(
        token.transferFrom(user1.address, user2.address, ethers.parseUnits("500", 18))
      ).to.be.revertedWithCustomError(token, "ERC20FrozenAccount")
        .withArgs(user2.address);
    });

    it("暂停时不能冻结或解冻账户", async function () {
      const { token, user1 } = await loadFixture(deployTokenFixture);
      
      await token.pause();
      
      await expect(
        token.freezeAccount(user1.address)
      ).to.be.revertedWithCustomError(token, "EnforcedPause");
      
      await expect(
        token.unfreezeAccount(user1.address)
      ).to.be.revertedWithCustomError(token, "EnforcedPause");
    });
  });

  describe("批量转账功能", function () {
    it("应该成功执行批量转账", async function () {
      const { token, owner, user1, user2, user3 } = await loadFixture(deployTokenFixture);
      
      const recipients = [user1.address, user2.address, user3.address];
      const amounts = [
        ethers.parseUnits("100", 18),
        ethers.parseUnits("200", 18),
        ethers.parseUnits("300", 18)
      ];
      
      await token.batchTransfer(recipients, amounts);
      
      expect(await token.balanceOf(user1.address)).to.equal(amounts[0]);
      expect(await token.balanceOf(user2.address)).to.equal(amounts[1]);
      expect(await token.balanceOf(user3.address)).to.equal(amounts[2]);
    });

    it("接收者和金额数组长度不匹配时应该失败", async function () {
      const { token, user1, user2 } = await loadFixture(deployTokenFixture);
      
      const recipients = [user1.address, user2.address];
      const amounts = [ethers.parseUnits("100", 18)]; // 只有一个金额
      
      await expect(
        token.batchTransfer(recipients, amounts)
      ).to.be.revertedWithCustomError(token, "InvalidRecipientAndAmount");
    });

    it("暂停时批量转账应该失败", async function () {
      const { token, user1, user2 } = await loadFixture(deployTokenFixture);
      
      await token.pause();
      
      const recipients = [user1.address, user2.address];
      const amounts = [ethers.parseUnits("100", 18), ethers.parseUnits("200", 18)];
      
      await expect(
        token.batchTransfer(recipients, amounts)
      ).to.be.revertedWithCustomError(token, "EnforcedPause");
    });

    it("批量转账到冻结账户应该失败", async function () {
      const { token, user1, user2 } = await loadFixture(deployTokenFixture);
      
      // 冻结user2
      await token.freezeAccount(user2.address);
      
      const recipients = [user1.address, user2.address];
      const amounts = [ethers.parseUnits("100", 18), ethers.parseUnits("200", 18)];
      
      // 批量转账应该在第二个转账时失败
      await expect(
        token.batchTransfer(recipients, amounts)
      ).to.be.revertedWithCustomError(token, "ERC20FrozenAccount")
        .withArgs(user2.address);
      
      // 由于交易回滚，第一个转账也不会成功
      expect(await token.balanceOf(user1.address)).to.equal(0);
    });
  });

  describe("元数据管理", function () {
    it("所有者应该能够更新元数据", async function () {
      const { token, owner } = await loadFixture(deployTokenFixture);
      
      const newMetadata = "Updated Metadata";
      await token.setMetadata(newMetadata);
      
      expect(await token.metadata()).to.equal(newMetadata);
    });

    it("非所有者不能更新元数据", async function () {
      const { token, user1 } = await loadFixture(deployTokenFixture);
      
      await expect(
        token.connect(user1).setMetadata("New Metadata")
      ).to.be.revertedWithCustomError(token, "OwnableUnauthorizedAccount")
        .withArgs(user1.address);
    });
  });

  describe("权限管理（AccessControl）", function () {
    it("所有者默认具有所有角色权限", async function () {
      const { token, owner } = await loadFixture(deployTokenFixture);
      
      const MINT_ROLE = await token.MINT_ROLE();
      const MANAGE_ROLE = await token.MANAGE_ROLE();
      
      expect(await token.hasRole(MINT_ROLE, owner.address)).to.be.true;
      expect(await token.hasRole(MANAGE_ROLE, owner.address)).to.be.true;
    });

    it("具有MANAGE_ROLE的账户可以授予和撤销角色", async function () {
      const { token, owner, minter, user1 } = await loadFixture(deployTokenFixture);
      
      const MINT_ROLE = await token.MINT_ROLE();
      const MANAGE_ROLE = await token.MANAGE_ROLE();
      
      // 授予user1 MANAGE_ROLE
      await token.grantRole(MANAGE_ROLE, user1.address);
      
      // user1授予minter MINT_ROLE
      await token.connect(user1).grantRole(MINT_ROLE, minter.address);
      expect(await token.hasRole(MINT_ROLE, minter.address)).to.be.true;
      
      // user1撤销minter的MINT_ROLE
      await token.connect(user1).revokeRole(MINT_ROLE, minter.address);
      expect(await token.hasRole(MINT_ROLE, minter.address)).to.be.false;
    });

    it("没有MANAGE_ROLE的账户不能授予或撤销角色", async function () {
      const { token, user1, user2 } = await loadFixture(deployTokenFixture);
      
      const MINT_ROLE = await token.MINT_ROLE();
      const MANAGE_ROLE = await token.MANAGE_ROLE();
      
      await expect(
        token.connect(user1).grantRole(MINT_ROLE, user2.address)
      ).to.be.revertedWithCustomError(token, "AccessControlUnauthorizedAccount")
        .withArgs(user1.address, MANAGE_ROLE);
      
      await expect(
        token.connect(user1).revokeRole(MINT_ROLE, user2.address)
      ).to.be.revertedWithCustomError(token, "AccessControlUnauthorizedAccount")
        .withArgs(user1.address, MANAGE_ROLE);
    });

    it("授予角色应该触发事件", async function () {
      const { token, owner, user1 } = await loadFixture(deployTokenFixture);
      
      const MINT_ROLE = await token.MINT_ROLE();
      
      await expect(token.grantRole(MINT_ROLE, user1.address))
        .to.emit(token, "RoleGranted")
        .withArgs(MINT_ROLE, user1.address, owner.address);
    });

    it("撤销角色应该触发事件", async function () {
      const { token, owner, user1 } = await loadFixture(deployTokenFixture);
      
      const MINT_ROLE = await token.MINT_ROLE();
      
      // 先授予角色
      await token.grantRole(MINT_ROLE, user1.address);
      
      // 撤销角色
      await expect(token.revokeRole(MINT_ROLE, user1.address))
        .to.emit(token, "RoleRevoked")
        .withArgs(MINT_ROLE, user1.address, owner.address);
    });

    it("重复授予相同角色不应触发事件", async function () {
      const { token, user1 } = await loadFixture(deployTokenFixture);
      
      const MINT_ROLE = await token.MINT_ROLE();
      
      // 第一次授予
      await token.grantRole(MINT_ROLE, user1.address);
      
      // 第二次授予不应触发事件
      await expect(token.grantRole(MINT_ROLE, user1.address))
        .to.not.emit(token, "RoleGranted");
    });

    it("撤销不存在的角色不应触发事件", async function () {
      const { token, user1 } = await loadFixture(deployTokenFixture);
      
      const MINT_ROLE = await token.MINT_ROLE();
      
      // 撤销从未授予的角色
      await expect(token.revokeRole(MINT_ROLE, user1.address))
        .to.not.emit(token, "RoleRevoked");
    });
  });

  describe("ERC20Permit功能", function () {
    it("应该支持permit功能", async function () {
      const { token, owner, user1, user2 } = await loadFixture(deployTokenFixture);
      
      const amount = ethers.parseUnits("100", 18);
      const deadline = Math.floor(Date.now() / 1000) + 3600; // 1小时后
      
      // 创建permit签名
      const domain = {
        name: await token.name(),
        version: "1",
        chainId: (await ethers.provider.getNetwork()).chainId,
        verifyingContract: await token.getAddress()
      };
      
      const types = {
        Permit: [
          { name: "owner", type: "address" },
          { name: "spender", type: "address" },
          { name: "value", type: "uint256" },
          { name: "nonce", type: "uint256" },
          { name: "deadline", type: "uint256" }
        ]
      };
      
      const nonce = await token.nonces(owner.address);
      
      const value = {
        owner: owner.address,
        spender: user1.address,
        value: amount,
        nonce: nonce,
        deadline: deadline
      };
      
      const signature = await owner.signTypedData(domain, types, value);
      const { v, r, s } = ethers.Signature.from(signature);
      
      // 使用permit
      await token.permit(
        owner.address,
        user1.address,
        amount,
        deadline,
        v,
        r,
        s
      );
      
      // 验证授权
      expect(await token.allowance(owner.address, user1.address)).to.equal(amount);
      
      // 使用授权转账
      await token.connect(user1).transferFrom(owner.address, user2.address, amount);
      expect(await token.balanceOf(user2.address)).to.equal(amount);
    });
  });

  describe("Multicall功能", function () {
    it("应该支持批量调用", async function () {
      const { token, owner, user1, user2 } = await loadFixture(deployTokenFixture);
      
      const amount1 = ethers.parseUnits("100", 18);
      const amount2 = ethers.parseUnits("200", 18);
      
      // 编码多个函数调用
      const calls = [
        token.interface.encodeFunctionData("transfer", [user1.address, amount1]),
        token.interface.encodeFunctionData("transfer", [user2.address, amount2])
      ];
      
      // 执行multicall
      await token.multicall(calls);
      
      // 验证结果
      expect(await token.balanceOf(user1.address)).to.equal(amount1);
      expect(await token.balanceOf(user2.address)).to.equal(amount2);
    });
  });

  describe("零地址上限", function () {
    it("零上限应该允许无限铸造", async function () {
      const [owner] = await ethers.getSigners();
      const Token = await ethers.getContractFactory("Token");
      
      const token = await Token.deploy(
        "Test",
        "TEST",
        18,
        0, // 零上限
        0,
        owner.address,
        ""
      );
      
      // 授予MINT_ROLE
      const MINT_ROLE = await token.MINT_ROLE();
      await token.grantRole(MINT_ROLE, owner.address);
      
      // 应该可以铸造大量代币
      const largeAmount = ethers.parseUnits("1000000000", 18);
      await token.mint(owner.address, largeAmount);
      
      expect(await token.balanceOf(owner.address)).to.equal(largeAmount);
      expect(await token.cap()).to.equal(0);
    });
  });
});