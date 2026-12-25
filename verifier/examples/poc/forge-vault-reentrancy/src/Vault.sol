// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.20;

/// A synthetic vault that pays before it updates its books.
contract Vault {
    mapping(address => uint256) public balanceOf;

    function deposit() external payable {
        balanceOf[msg.sender] += msg.value;
    }

    function withdraw() external virtual {
        uint256 amount = balanceOf[msg.sender];
        (bool sent,) = msg.sender.call{value: amount}("");
        require(sent, "not sent");
        balanceOf[msg.sender] = 0;
    }
}

/// The same vault with the two steps in the right order.
contract FixedVault is Vault {
    function withdraw() external override {
        uint256 amount = balanceOf[msg.sender];
        balanceOf[msg.sender] = 0;
        (bool sent,) = msg.sender.call{value: amount}("");
        require(sent, "not sent");
    }
}
