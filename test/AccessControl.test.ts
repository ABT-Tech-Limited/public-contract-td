import { loadFixture } from "@nomicfoundation/hardhat-toolbox/network-helpers";
import { expect } from "chai";
import { ethers } from "hardhat";
import { HardhatEthersSigner } from "@nomicfoundation/hardhat-ethers/signers";

describe("AccessControl", function () {
  // 部署测试合约的固定装置
  async function deployAccessControlFixture() {
    const [owner, admin, user1, user2, user3] = await ethers.getSigners();
    
    // 部署AccessControlMock合约
    const AccessControlMock = await ethers.getContractFactory("AccessControlMock");
    const accessControl = await AccessControlMock.deploy(owner.address);
    
    return {
      accessControl,
      owner,
      admin,
      user1,
      user2,
      user3
    };
  }

  describe("角色管理", function () {
    it("所有者应该默认拥有所有角色权限", async function () {
      const { accessControl, owner } = await loadFixture(deployAccessControlFixture);
      
      const MANAGE_ROLE = await accessControl.MANAGE_ROLE();
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      expect(await accessControl.hasRole(MANAGE_ROLE, owner.address)).to.be.true;
      expect(await accessControl.hasRole(TEST_ROLE, owner.address)).to.be.true;
    });

    it("非所有者账户默认不应该有任何角色", async function () {
      const { accessControl, user1 } = await loadFixture(deployAccessControlFixture);
      
      const MANAGE_ROLE = await accessControl.MANAGE_ROLE();
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      expect(await accessControl.hasRole(MANAGE_ROLE, user1.address)).to.be.false;
      expect(await accessControl.hasRole(TEST_ROLE, user1.address)).to.be.false;
    });
  });

  describe("授予角色", function () {
    it("具有MANAGE_ROLE的账户可以授予角色", async function () {
      const { accessControl, owner, user1 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 所有者（默认有MANAGE_ROLE）授予user1 TEST_ROLE
      await accessControl.grantRole(TEST_ROLE, user1.address);
      
      expect(await accessControl.hasRole(TEST_ROLE, user1.address)).to.be.true;
    });

    it("授予角色应该触发RoleGranted事件", async function () {
      const { accessControl, owner, user1 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      await expect(accessControl.grantRole(TEST_ROLE, user1.address))
        .to.emit(accessControl, "RoleGranted")
        .withArgs(TEST_ROLE, user1.address, owner.address);
    });

    it("重复授予相同角色不应该触发事件", async function () {
      const { accessControl, user1 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 第一次授予
      await accessControl.grantRole(TEST_ROLE, user1.address);
      
      // 第二次授予不应触发事件
      await expect(accessControl.grantRole(TEST_ROLE, user1.address))
        .to.not.emit(accessControl, "RoleGranted");
    });

    it("没有MANAGE_ROLE的账户不能授予角色", async function () {
      const { accessControl, user1, user2 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      const MANAGE_ROLE = await accessControl.MANAGE_ROLE();
      
      await expect(
        accessControl.connect(user1).grantRole(TEST_ROLE, user2.address)
      ).to.be.revertedWithCustomError(accessControl, "AccessControlUnauthorizedAccount")
        .withArgs(user1.address, MANAGE_ROLE);
    });

    it("被授予MANAGE_ROLE的账户可以授予其他角色", async function () {
      const { accessControl, admin, user1 } = await loadFixture(deployAccessControlFixture);
      
      const MANAGE_ROLE = await accessControl.MANAGE_ROLE();
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 授予admin MANAGE_ROLE
      await accessControl.grantRole(MANAGE_ROLE, admin.address);
      
      // admin可以授予其他角色
      await accessControl.connect(admin).grantRole(TEST_ROLE, user1.address);
      
      expect(await accessControl.hasRole(TEST_ROLE, user1.address)).to.be.true;
    });
  });

  describe("撤销角色", function () {
    it("具有MANAGE_ROLE的账户可以撤销角色", async function () {
      const { accessControl, owner, user1 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 先授予角色
      await accessControl.grantRole(TEST_ROLE, user1.address);
      expect(await accessControl.hasRole(TEST_ROLE, user1.address)).to.be.true;
      
      // 撤销角色
      await accessControl.revokeRole(TEST_ROLE, user1.address);
      expect(await accessControl.hasRole(TEST_ROLE, user1.address)).to.be.false;
    });

    it("撤销角色应该触发RoleRevoked事件", async function () {
      const { accessControl, owner, user1 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 先授予角色
      await accessControl.grantRole(TEST_ROLE, user1.address);
      
      // 撤销角色
      await expect(accessControl.revokeRole(TEST_ROLE, user1.address))
        .to.emit(accessControl, "RoleRevoked")
        .withArgs(TEST_ROLE, user1.address, owner.address);
    });

    it("撤销不存在的角色不应该触发事件", async function () {
      const { accessControl, user1 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 撤销从未授予的角色
      await expect(accessControl.revokeRole(TEST_ROLE, user1.address))
        .to.not.emit(accessControl, "RoleRevoked");
    });

    it("没有MANAGE_ROLE的账户不能撤销角色", async function () {
      const { accessControl, user1, user2 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      const MANAGE_ROLE = await accessControl.MANAGE_ROLE();
      
      // 先由所有者授予user2 TEST_ROLE
      await accessControl.grantRole(TEST_ROLE, user2.address);
      
      // user1（没有MANAGE_ROLE）尝试撤销
      await expect(
        accessControl.connect(user1).revokeRole(TEST_ROLE, user2.address)
      ).to.be.revertedWithCustomError(accessControl, "AccessControlUnauthorizedAccount")
        .withArgs(user1.address, MANAGE_ROLE);
    });
  });

  describe("onlyRole修饰符", function () {
    it("具有所需角色的账户可以调用受保护的函数", async function () {
      const { accessControl, user1 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 授予user1 TEST_ROLE
      await accessControl.grantRole(TEST_ROLE, user1.address);
      
      // user1可以调用受保护的函数
      expect(await accessControl.connect(user1).protectedFunction()).to.be.true;
    });

    it("没有所需角色的账户不能调用受保护的函数", async function () {
      const { accessControl, user1 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // user1没有TEST_ROLE，不能调用受保护的函数
      await expect(
        accessControl.connect(user1).protectedFunction()
      ).to.be.revertedWithCustomError(accessControl, "AccessControlUnauthorizedAccount")
        .withArgs(user1.address, TEST_ROLE);
    });

    it("所有者总是可以调用受保护的函数", async function () {
      const { accessControl, owner } = await loadFixture(deployAccessControlFixture);
      
      // 所有者即使没有显式授予角色，也可以调用
      expect(await accessControl.protectedFunction()).to.be.true;
    });
  });

  describe("多角色管理", function () {
    it("一个账户可以拥有多个角色", async function () {
      const { accessControl, user1 } = await loadFixture(deployAccessControlFixture);
      
      const MANAGE_ROLE = await accessControl.MANAGE_ROLE();
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 授予user1多个角色
      await accessControl.grantRole(MANAGE_ROLE, user1.address);
      await accessControl.grantRole(TEST_ROLE, user1.address);
      
      expect(await accessControl.hasRole(MANAGE_ROLE, user1.address)).to.be.true;
      expect(await accessControl.hasRole(TEST_ROLE, user1.address)).to.be.true;
    });

    it("撤销一个角色不影响其他角色", async function () {
      const { accessControl, user1 } = await loadFixture(deployAccessControlFixture);
      
      const MANAGE_ROLE = await accessControl.MANAGE_ROLE();
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 授予user1多个角色
      await accessControl.grantRole(MANAGE_ROLE, user1.address);
      await accessControl.grantRole(TEST_ROLE, user1.address);
      
      // 撤销TEST_ROLE
      await accessControl.revokeRole(TEST_ROLE, user1.address);
      
      // MANAGE_ROLE应该仍然存在
      expect(await accessControl.hasRole(MANAGE_ROLE, user1.address)).to.be.true;
      expect(await accessControl.hasRole(TEST_ROLE, user1.address)).to.be.false;
    });
  });

  describe("角色层次", function () {
    it("MANAGE_ROLE持有者可以授予和撤销MANAGE_ROLE", async function () {
      const { accessControl, admin, user1 } = await loadFixture(deployAccessControlFixture);
      
      const MANAGE_ROLE = await accessControl.MANAGE_ROLE();
      
      // 授予admin MANAGE_ROLE
      await accessControl.grantRole(MANAGE_ROLE, admin.address);
      
      // admin可以授予其他人MANAGE_ROLE
      await accessControl.connect(admin).grantRole(MANAGE_ROLE, user1.address);
      expect(await accessControl.hasRole(MANAGE_ROLE, user1.address)).to.be.true;
      
      // admin可以撤销MANAGE_ROLE
      await accessControl.connect(admin).revokeRole(MANAGE_ROLE, user1.address);
      expect(await accessControl.hasRole(MANAGE_ROLE, user1.address)).to.be.false;
    });
  });

  describe("边界情况", function () {
    it("可以授予角色给零地址", async function () {
      const { accessControl } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      const zeroAddress = ethers.ZeroAddress;
      
      // 授予零地址角色 - 不会报错但也没有实际意义
      await accessControl.grantRole(TEST_ROLE, zeroAddress);
      
      // 零地址拥有该角色（虽然没有实际意义）
      expect(await accessControl.hasRole(TEST_ROLE, zeroAddress)).to.be.true;
    });

    it("可以查询任意角色的存在性", async function () {
      const { accessControl, user1 } = await loadFixture(deployAccessControlFixture);
      
      // 创建一个随机的角色标识符
      const RANDOM_ROLE = ethers.keccak256(ethers.toUtf8Bytes("RANDOM_ROLE"));
      
      // 查询不存在的角色
      expect(await accessControl.hasRole(RANDOM_ROLE, user1.address)).to.be.false;
      
      // 授予这个角色
      await accessControl.grantRole(RANDOM_ROLE, user1.address);
      
      // 现在应该返回true
      expect(await accessControl.hasRole(RANDOM_ROLE, user1.address)).to.be.true;
    });
  });

  describe("所有权相关", function () {
    it("所有权转移后，新所有者应该拥有所有角色", async function () {
      const { accessControl, owner, user1 } = await loadFixture(deployAccessControlFixture);
      
      const MANAGE_ROLE = await accessControl.MANAGE_ROLE();
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 转移所有权
      await accessControl.transferOwnership(user1.address);
      
      // 新所有者应该拥有所有角色
      expect(await accessControl.hasRole(MANAGE_ROLE, user1.address)).to.be.true;
      expect(await accessControl.hasRole(TEST_ROLE, user1.address)).to.be.true;
      
      // 旧所有者不再自动拥有角色（除非显式授予）
      expect(await accessControl.hasRole(MANAGE_ROLE, owner.address)).to.be.false;
      expect(await accessControl.hasRole(TEST_ROLE, owner.address)).to.be.false;
    });

    it("放弃所有权后，原所有者不再自动拥有角色", async function () {
      const { accessControl, owner } = await loadFixture(deployAccessControlFixture);
      
      const MANAGE_ROLE = await accessControl.MANAGE_ROLE();
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 先显式授予owner角色
      await accessControl.grantRole(MANAGE_ROLE, owner.address);
      await accessControl.grantRole(TEST_ROLE, owner.address);
      
      // 放弃所有权
      await accessControl.renounceOwnership();
      
      // owner应该仍然拥有显式授予的角色
      expect(await accessControl.hasRole(MANAGE_ROLE, owner.address)).to.be.true;
      expect(await accessControl.hasRole(TEST_ROLE, owner.address)).to.be.true;
      
      // 但不再因为是所有者而自动拥有角色
      // 这可以通过授予一个新角色并检查owner是否自动获得来验证
      const NEW_ROLE = ethers.keccak256(ethers.toUtf8Bytes("NEW_ROLE"));
      expect(await accessControl.hasRole(NEW_ROLE, owner.address)).to.be.false;
    });
  });

  describe("内部函数", function () {
    it("_grantRole应该正确工作", async function () {
      const { accessControl, user1 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 通过公开函数授予角色（内部调用_grantRole）
      await accessControl.grantRole(TEST_ROLE, user1.address);
      
      expect(await accessControl.hasRole(TEST_ROLE, user1.address)).to.be.true;
    });

    it("_revokeRole应该正确工作", async function () {
      const { accessControl, user1 } = await loadFixture(deployAccessControlFixture);
      
      const TEST_ROLE = await accessControl.TEST_ROLE();
      
      // 先授予角色
      await accessControl.grantRole(TEST_ROLE, user1.address);
      
      // 撤销角色（内部调用_revokeRole）
      await accessControl.revokeRole(TEST_ROLE, user1.address);
      
      expect(await accessControl.hasRole(TEST_ROLE, user1.address)).to.be.false;
    });
  });
});