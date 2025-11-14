import { expect } from "chai";
import { ethers } from "hardhat";
import { SignerWithAddress } from "@nomicfoundation/hardhat-ethers/signers";
import { TokenSubscribe, Token } from "../typechain-types";

describe("TokenSubscribe", function () {
  let tokenSubscribe: TokenSubscribe;
  let targetToken: Token;
  let paymentToken: Token;
  let owner: SignerWithAddress;
  let recipient: SignerWithAddress;
  let authorizedSigner: SignerWithAddress;
  let user1: SignerWithAddress;
  let user2: SignerWithAddress;
  let user3: SignerWithAddress;

  const DOMAIN_NAME = "TokenSubscribe";
  const DOMAIN_VERSION = "1";

  beforeEach(async function () {
    [owner, recipient, authorizedSigner, user1, user2, user3] = await ethers.getSigners();

    // Deploy target token
    const TokenFactory = await ethers.getContractFactory("Token");
    targetToken = await TokenFactory.deploy(
      "Target Token",     // name
      "TGT",             // symbol
      18,                // decimals
      0,                 // maxSupply (0 = unlimited)
      ethers.parseUnits("1000000", 18), // initialSupply
      owner.address,     // tokenOwner
      ""                 // metadata
    );

    // Deploy payment token for testing
    paymentToken = await TokenFactory.deploy(
      "Payment Token",   // name
      "PAY",            // symbol
      18,               // decimals
      0,                // maxSupply (0 = unlimited)
      ethers.parseUnits("1000000", 18), // initialSupply
      owner.address,    // tokenOwner
      ""                // metadata
    );

    // Initialize exchange rules
    const exchangeRules = [
      {
        paymentToken: ethers.ZeroAddress, // ETH
        paymentBaseUnit: ethers.parseEther("0.1"), // 0.1 ETH minimum
        amountPerUnit: ethers.parseUnits("100", 18), // 100 target tokens per unit
      },
      {
        paymentToken: await paymentToken.getAddress(), // ERC20 token
        paymentBaseUnit: ethers.parseUnits("10", 18), // 10 PAY minimum
        amountPerUnit: ethers.parseUnits("50", 18), // 50 target tokens per unit
      }
    ];

    // Deploy TokenSubscribe contract
    const TokenSubscribeFactory = await ethers.getContractFactory("TokenSubscribe");
    tokenSubscribe = await TokenSubscribeFactory.deploy(
      await targetToken.getAddress(),
      recipient.address,
      authorizedSigner.address,
      exchangeRules,
      owner.address
    );

    // Grant minter role to TokenSubscribe contract
    await targetToken.connect(owner).grantRole(
      await targetToken.MINT_ROLE(),
      await tokenSubscribe.getAddress()
    );

    // Transfer some payment tokens to users for testing
    await paymentToken.connect(owner).transfer(user1.address, ethers.parseUnits("1000", 18));
    await paymentToken.connect(owner).transfer(user2.address, ethers.parseUnits("1000", 18));
  });

  describe("Deployment", function () {
    it("Should set the correct initial parameters", async function () {
      expect(await tokenSubscribe.targetToken()).to.equal(await targetToken.getAddress());
      expect(await tokenSubscribe.recipient()).to.equal(recipient.address);
      expect(await tokenSubscribe.authorizedSigner()).to.equal(authorizedSigner.address);
      expect(await tokenSubscribe.owner()).to.equal(owner.address);
    });

    it("Should initialize exchange rules correctly", async function () {
      const rules = await tokenSubscribe.getAllExchangeRules();
      expect(rules.length).to.equal(2);
      
      expect(rules[0].paymentToken).to.equal(ethers.ZeroAddress);
      expect(rules[0].paymentBaseUnit).to.equal(ethers.parseEther("0.1"));
      expect(rules[0].amountPerUnit).to.equal(ethers.parseUnits("100", 18));
    });

    it("Should revert with invalid parameters", async function () {
      const TokenSubscribeFactory = await ethers.getContractFactory("TokenSubscribe");
      
      // Create a simple exchange rule for testing
      const testExchangeRules = [{
        paymentToken: ethers.ZeroAddress,
        paymentBaseUnit: ethers.parseEther("0.1"),
        amountPerUnit: ethers.parseUnits("100", 18),
      }];
      
      await expect(
        TokenSubscribeFactory.deploy(
          ethers.ZeroAddress, // Invalid target token
          recipient.address,
          authorizedSigner.address,
          testExchangeRules,
          owner.address
        )
      ).to.be.revertedWithCustomError(tokenSubscribe, "InvalidAddress");
    });
  });

  describe("EIP712 Signature Helpers", function () {
    it("Should return correct domain separator", async function () {
      const domain = {
        name: DOMAIN_NAME,
        version: DOMAIN_VERSION,
        chainId: (await ethers.provider.getNetwork()).chainId,
        verifyingContract: await tokenSubscribe.getAddress(),
      };

      const expectedDomainSeparator = ethers.TypedDataEncoder.hashDomain(domain);
      const actualDomainSeparator = await tokenSubscribe.getDomainSeparator();
      
      expect(actualDomainSeparator).to.equal(expectedDomainSeparator);
    });

    it("Should generate correct typed data hash", async function () {
      const permit = {
        deadline: Math.floor(Date.now() / 1000) + 3600, // 1 hour from now
        nonce: 1,
        paymentToken: ethers.ZeroAddress,
        paymentAmount: ethers.parseEther("0.1"),
        subscriber: user1.address,
      };

      const domain = {
        name: DOMAIN_NAME,
        version: DOMAIN_VERSION,
        chainId: (await ethers.provider.getNetwork()).chainId,
        verifyingContract: await tokenSubscribe.getAddress(),
      };

      const types = {
        SubscribePermit: [
          { name: "deadline", type: "uint256" },
          { name: "nonce", type: "uint256" },
          { name: "paymentToken", type: "address" },
          { name: "paymentAmount", type: "uint256" },
          { name: "subscriber", type: "address" },
        ],
      };

      const expectedHash = ethers.TypedDataEncoder.hash(domain, types, permit);
      const actualHash = await tokenSubscribe.getPermitTypedDataHash(permit);
      
      expect(actualHash).to.equal(expectedHash);
    });
  });

  async function createValidPermit(
    paymentToken: string,
    paymentAmount: bigint,
    subscriber: string,
    nonce: number = 1,
    deadline?: number
  ) {
    const permitDeadline = deadline || Math.floor(Date.now() / 1000) + 3600;
    
    const permit = {
      deadline: permitDeadline,
      nonce,
      paymentToken,
      paymentAmount,
      subscriber,
    };

    const domain = {
      name: DOMAIN_NAME,
      version: DOMAIN_VERSION,
      chainId: (await ethers.provider.getNetwork()).chainId,
      verifyingContract: await tokenSubscribe.getAddress(),
    };

    const types = {
      SubscribePermit: [
        { name: "deadline", type: "uint256" },
        { name: "nonce", type: "uint256" },
        { name: "paymentToken", type: "address" },
        { name: "paymentAmount", type: "uint256" },
        { name: "subscriber", type: "address" },
      ],
    };

    const signature = await authorizedSigner.signTypedData(domain, types, permit);
    
    return { permit, signature };
  }

  describe("Permit Validation", function () {
    it("Should validate correct permit", async function () {
      const { permit, signature } = await createValidPermit(
        ethers.ZeroAddress,
        ethers.parseEther("0.1"),
        user1.address
      );

      const isValid = await tokenSubscribe.isValidPermit(permit, signature);
      expect(isValid).to.be.true;
    });

    it("Should reject expired permit", async function () {
      const expiredDeadline = Math.floor(Date.now() / 1000) - 3600; // 1 hour ago
      const { permit, signature } = await createValidPermit(
        ethers.ZeroAddress,
        ethers.parseEther("0.1"),
        user1.address,
        1,
        expiredDeadline
      );

      const isValid = await tokenSubscribe.isValidPermit(permit, signature);
      expect(isValid).to.be.false;
    });

    it("Should reject permit with wrong signature", async function () {
      const { permit } = await createValidPermit(
        ethers.ZeroAddress,
        ethers.parseEther("0.1"),
        user1.address
      );

      // Sign with wrong signer
      const domain = {
        name: DOMAIN_NAME,
        version: DOMAIN_VERSION,
        chainId: (await ethers.provider.getNetwork()).chainId,
        verifyingContract: await tokenSubscribe.getAddress(),
      };

      const types = {
        SubscribePermit: [
          { name: "deadline", type: "uint256" },
          { name: "nonce", type: "uint256" },
          { name: "paymentToken", type: "address" },
          { name: "paymentAmount", type: "uint256" },
          { name: "subscriber", type: "address" },
        ],
      };

      const wrongSignature = await user1.signTypedData(domain, types, permit);
      
      const isValid = await tokenSubscribe.isValidPermit(permit, wrongSignature);
      expect(isValid).to.be.false;
    });
  });

  describe("ETH Subscription", function () {
    it("Should successfully subscribe with ETH", async function () {
      const paymentAmount = ethers.parseEther("0.2"); // 2 units
      const expectedMintAmount = ethers.parseUnits("200", 18); // 2 * 100 tokens

      const { permit, signature } = await createValidPermit(
        ethers.ZeroAddress,
        paymentAmount,
        user1.address
      );

      const initialRecipientBalance = await ethers.provider.getBalance(recipient.address);
      const initialUserTokenBalance = await targetToken.balanceOf(user1.address);

      await expect(
        tokenSubscribe.connect(user1).subscribeWithETH(permit, signature, { value: paymentAmount })
      )
        .to.emit(tokenSubscribe, "TokenSubscribed")
        .withArgs(user1.address, await targetToken.getAddress(), ethers.ZeroAddress, paymentAmount, expectedMintAmount, permit.nonce);

      // Check balances
      const finalRecipientBalance = await ethers.provider.getBalance(recipient.address);
      const finalUserTokenBalance = await targetToken.balanceOf(user1.address);

      expect(finalRecipientBalance - initialRecipientBalance).to.equal(paymentAmount);
      expect(finalUserTokenBalance - initialUserTokenBalance).to.equal(expectedMintAmount);

      // Check statistics
      expect(await tokenSubscribe.totalSubscribedByToken(ethers.ZeroAddress)).to.equal(paymentAmount);
      expect(await tokenSubscribe.userSubscribedAmount(user1.address)).to.equal(expectedMintAmount);

      // Check nonce is used
      expect(await tokenSubscribe.usedNonces(1)).to.be.true;
    });

    it("Should revert with mismatched payment amount", async function () {
      const { permit, signature } = await createValidPermit(
        ethers.ZeroAddress,
        ethers.parseEther("0.1"),
        user1.address
      );

      await expect(
        tokenSubscribe.connect(user1).subscribeWithETH(permit, signature, { 
          value: ethers.parseEther("0.2") // Different from permit
        })
      ).to.be.revertedWithCustomError(tokenSubscribe, "InvalidAmount");
    });

    it("Should revert with non-multiple of base unit", async function () {
      const { permit, signature } = await createValidPermit(
        ethers.ZeroAddress,
        ethers.parseEther("0.15"), // Not multiple of 0.1
        user1.address
      );

      await expect(
        tokenSubscribe.connect(user1).subscribeWithETH(permit, signature, { 
          value: ethers.parseEther("0.15")
        })
      ).to.be.revertedWithCustomError(tokenSubscribe, "NotMultipleOfBaseUnit");
    });

    it("Should revert with wrong subscriber", async function () {
      const { permit, signature } = await createValidPermit(
        ethers.ZeroAddress,
        ethers.parseEther("0.1"),
        user1.address
      );

      await expect(
        tokenSubscribe.connect(user2).subscribeWithETH(permit, signature, { 
          value: ethers.parseEther("0.1")
        })
      ).to.be.revertedWithCustomError(tokenSubscribe, "UnauthorizedCaller");
    });

    it("Should revert with used nonce", async function () {
      const { permit, signature } = await createValidPermit(
        ethers.ZeroAddress,
        ethers.parseEther("0.1"),
        user1.address
      );

      // First subscription
      await tokenSubscribe.connect(user1).subscribeWithETH(permit, signature, { 
        value: ethers.parseEther("0.1")
      });

      // Try to reuse the same permit
      await expect(
        tokenSubscribe.connect(user1).subscribeWithETH(permit, signature, { 
          value: ethers.parseEther("0.1")
        })
      ).to.be.revertedWithCustomError(tokenSubscribe, "InvalidNonce");
    });
  });

  describe("Token Subscription", function () {
    beforeEach(async function () {
      // Approve payment tokens
      await paymentToken.connect(user1).approve(
        await tokenSubscribe.getAddress(),
        ethers.parseUnits("1000", 18)
      );
    });

    it("Should successfully subscribe with ERC20 token", async function () {
      const paymentAmount = ethers.parseUnits("20", 18); // 2 units
      const expectedMintAmount = ethers.parseUnits("100", 18); // 2 * 50 tokens

      const { permit, signature } = await createValidPermit(
        await paymentToken.getAddress(),
        paymentAmount,
        user1.address
      );

      const initialRecipientBalance = await paymentToken.balanceOf(recipient.address);
      const initialUserTokenBalance = await targetToken.balanceOf(user1.address);

      await expect(
        tokenSubscribe.connect(user1).subscribeWithToken(permit, signature)
      )
        .to.emit(tokenSubscribe, "TokenSubscribed")
        .withArgs(user1.address, await targetToken.getAddress(), await paymentToken.getAddress(), paymentAmount, expectedMintAmount, permit.nonce);

      // Check balances
      const finalRecipientBalance = await paymentToken.balanceOf(recipient.address);
      const finalUserTokenBalance = await targetToken.balanceOf(user1.address);

      expect(finalRecipientBalance - initialRecipientBalance).to.equal(paymentAmount);
      expect(finalUserTokenBalance - initialUserTokenBalance).to.equal(expectedMintAmount);
    });

    it("Should revert when paying with ETH address in token function", async function () {
      const { permit, signature } = await createValidPermit(
        ethers.ZeroAddress,
        ethers.parseEther("0.1"),
        user1.address
      );

      await expect(
        tokenSubscribe.connect(user1).subscribeWithToken(permit, signature)
      ).to.be.revertedWithCustomError(tokenSubscribe, "TokenNotAllowed");
    });

    it("Should revert with insufficient allowance", async function () {
      const { permit, signature } = await createValidPermit(
        await paymentToken.getAddress(),
        ethers.parseUnits("20", 18),
        user2.address // user2 hasn't approved
      );

      await expect(
        tokenSubscribe.connect(user2).subscribeWithToken(permit, signature)
      ).to.be.revertedWithCustomError(paymentToken, "ERC20InsufficientAllowance");
    });
  });

  describe("Access Control", function () {
    it("Should allow owner to update recipient", async function () {
      await expect(
        tokenSubscribe.connect(owner).updateRecipient(user1.address)
      )
        .to.emit(tokenSubscribe, "RecipientUpdated")
        .withArgs(recipient.address, user1.address);

      expect(await tokenSubscribe.recipient()).to.equal(user1.address);
    });

    it("Should revert when non-owner tries to update recipient", async function () {
      await expect(
        tokenSubscribe.connect(user1).updateRecipient(user1.address)
      ).to.be.revertedWithCustomError(tokenSubscribe, "OwnableUnauthorizedAccount");
    });

    it("Should allow owner to update authorized signer", async function () {
      await expect(
        tokenSubscribe.connect(owner).updateAuthorizedSigner(user1.address)
      )
        .to.emit(tokenSubscribe, "AuthorizedSignerUpdated")
        .withArgs(authorizedSigner.address, user1.address);

      expect(await tokenSubscribe.authorizedSigner()).to.equal(user1.address);
    });

    it("Should allow owner to pause and unpause", async function () {
      // Pause
      await tokenSubscribe.connect(owner).pause();
      expect(await tokenSubscribe.paused()).to.be.true;

      // Try to subscribe while paused
      const { permit, signature } = await createValidPermit(
        ethers.ZeroAddress,
        ethers.parseEther("0.1"),
        user1.address
      );

      await expect(
        tokenSubscribe.connect(user1).subscribeWithETH(permit, signature, { 
          value: ethers.parseEther("0.1")
        })
      ).to.be.revertedWithCustomError(tokenSubscribe, "EnforcedPause");

      // Unpause
      await tokenSubscribe.connect(owner).unpause();
      expect(await tokenSubscribe.paused()).to.be.false;

      // Should work after unpause
      await expect(
        tokenSubscribe.connect(user1).subscribeWithETH(permit, signature, { 
          value: ethers.parseEther("0.1")
        })
      ).to.not.be.reverted;
    });
  });

  describe("Exchange Rules Management", function () {
    it("Should update exchange rules", async function () {
      const newRules = [
        {
          paymentToken: ethers.ZeroAddress,
          paymentBaseUnit: ethers.parseEther("0.05"), // Changed base unit
          amountPerUnit: ethers.parseUnits("200", 18), // Changed amount
        },
      ];

      await expect(
        tokenSubscribe.connect(owner).updateExchangeRules(newRules)
      ).to.emit(tokenSubscribe, "ExchangeRulesUpdated");

      const rules = await tokenSubscribe.getAllExchangeRules();
      expect(rules.length).to.equal(1);
      expect(rules[0].paymentBaseUnit).to.equal(ethers.parseEther("0.05"));
      expect(rules[0].amountPerUnit).to.equal(ethers.parseUnits("200", 18));
    });

    it("Should revert with empty rules array", async function () {
      await expect(
        tokenSubscribe.connect(owner).updateExchangeRules([])
      ).to.be.revertedWithCustomError(tokenSubscribe, "InvalidAmount");
    });

    it("Should revert with duplicate payment tokens", async function () {
      const duplicateRules = [
        {
          paymentToken: ethers.ZeroAddress,
          paymentBaseUnit: ethers.parseEther("0.1"),
          amountPerUnit: ethers.parseUnits("100", 18),
        },
        {
          paymentToken: ethers.ZeroAddress, // Duplicate
          paymentBaseUnit: ethers.parseEther("0.2"),
          amountPerUnit: ethers.parseUnits("200", 18),
        },
      ];

      await expect(
        tokenSubscribe.connect(owner).updateExchangeRules(duplicateRules)
      ).to.be.revertedWithCustomError(tokenSubscribe, "TokenNotAllowed");
    });
  });

  describe("View Functions", function () {
    it("Should calculate correct subscribe amount", async function () {
      const paymentAmount = ethers.parseEther("0.3"); // 3 units
      const expectedAmount = ethers.parseUnits("300", 18); // 3 * 100

      const calculatedAmount = await tokenSubscribe.calculateSubscribeAmount(
        ethers.ZeroAddress,
        paymentAmount
      );

      expect(calculatedAmount).to.equal(expectedAmount);
    });

    it("Should return 0 for invalid payment amount", async function () {
      const invalidAmount = ethers.parseEther("0.15"); // Not multiple of base unit

      const calculatedAmount = await tokenSubscribe.calculateSubscribeAmount(
        ethers.ZeroAddress,
        invalidAmount
      );

      expect(calculatedAmount).to.equal(0);
    });

    it("Should get exchange rule correctly", async function () {
      const rule = await tokenSubscribe.getExchangeRule(ethers.ZeroAddress);
      
      expect(rule.paymentToken).to.equal(ethers.ZeroAddress);
      expect(rule.paymentBaseUnit).to.equal(ethers.parseEther("0.1"));
      expect(rule.amountPerUnit).to.equal(ethers.parseUnits("100", 18));
    });

    it("Should revert when getting non-existent rule", async function () {
      await expect(
        tokenSubscribe.getExchangeRule(user1.address)
      ).to.be.revertedWithCustomError(tokenSubscribe, "RuleNotFound");
    });
  });

  describe("Edge Cases", function () {
    it("Should reject direct ETH transfers", async function () {
      await expect(
        user1.sendTransaction({
          to: await tokenSubscribe.getAddress(),
          value: ethers.parseEther("1"),
        })
      ).to.be.revertedWith("Use subscribeWithETH() function");
    });

    it("Should handle large amounts correctly", async function () {
      const largeAmount = ethers.parseEther("100"); // 1000 units
      const expectedMintAmount = ethers.parseUnits("100000", 18); // 1000 * 100

      const { permit, signature } = await createValidPermit(
        ethers.ZeroAddress,
        largeAmount,
        user1.address
      );

      await expect(
        tokenSubscribe.connect(user1).subscribeWithETH(permit, signature, { value: largeAmount })
      ).to.not.be.reverted;

      expect(await targetToken.balanceOf(user1.address)).to.equal(expectedMintAmount);
    });

    it("Should handle multiple users correctly", async function () {
      const amount = ethers.parseEther("0.1");
      const expectedMint = ethers.parseUnits("100", 18);

      // User1 subscribes
      const { permit: permit1, signature: signature1 } = await createValidPermit(
        ethers.ZeroAddress,
        amount,
        user1.address,
        1
      );

      await tokenSubscribe.connect(user1).subscribeWithETH(permit1, signature1, { value: amount });

      // User2 subscribes
      const { permit: permit2, signature: signature2 } = await createValidPermit(
        ethers.ZeroAddress,
        amount,
        user2.address,
        2
      );

      await tokenSubscribe.connect(user2).subscribeWithETH(permit2, signature2, { value: amount });

      // Check individual balances
      expect(await targetToken.balanceOf(user1.address)).to.equal(expectedMint);
      expect(await targetToken.balanceOf(user2.address)).to.equal(expectedMint);

      // Check statistics
      expect(await tokenSubscribe.totalSubscribedByToken(ethers.ZeroAddress)).to.equal(amount * 2n);
      expect(await tokenSubscribe.userSubscribedAmount(user1.address)).to.equal(expectedMint);
      expect(await tokenSubscribe.userSubscribedAmount(user2.address)).to.equal(expectedMint);
    });
  });
});