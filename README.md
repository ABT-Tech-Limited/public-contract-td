## Project Overview

This project is dedicated to developing on-chain smart contracts for ABT TAAS, with a focus on the design and implementation of smart contracts.

---

## Token Smart Contract Features(LaunchpadToken)

### Basic Information
- **Token Name**: Name of the Token
- **Token Symbol**: Token Symbol on Explorer
- **Initial Supply**: Initial amount of tokens upon creation (Default: 0)
- **Max Supply**: Maximum supply of tokens (Default: 0, means infinite; or specify a max value)
- **Decimals**: Token divisibility (0-18, Default: 0)

### Token Configuration
- **Issue Token**: Ability to issue/mint tokens
- **Burn Token**: Ability to burn tokens
- **Transfer Token**: Ability to transfer tokens
- **Token Attributes**: Key-value pair metadata stored on the token

### Token Security Configuration
- **Blacklist Mechanism**: Add users to a blacklist (Available/Unavailable). Users on the blacklist cannot transfer tokens
- **Pause Token**: Ability to freeze all tokens on the network (Available/Unavailable)
- **Force Transfer**: Ability to force transfer tokens from Wallet A to Wallet B (Available/Unavailable). Only can force transfer from blacklist address.

### Token Behavior Characteristics
- Attributes are stored as key-value pairs in token metadata

---

## Usage Instructions
Further documentation on contract deployment and API usage will be provided later.