//! A synthetic pool that mints shares against its assets, rounding down.
#![forbid(unsafe_code)]

#[derive(Default)]
pub struct Pool {
    pub assets: u128,
    pub shares: u128,
    /// Shares and assets that count in the price and belong to nobody.
    pub offset: u128,
}

impl Pool {
    pub fn with_offset(offset: u128) -> Self {
        Pool { offset, ..Pool::default() }
    }

    pub fn deposit(&mut self, assets: u128) -> u128 {
        let shares = if self.shares + self.offset == 0 { assets } else { assets * (self.shares + self.offset) / (self.assets + self.offset.min(1)) };
        self.assets += assets;
        self.shares += shares;
        shares
    }

    /// A transfer to the pool, which mints nothing.
    pub fn donate(&mut self, assets: u128) {
        self.assets += assets;
    }

    pub fn redeem(&mut self, shares: u128) -> u128 {
        if shares == 0 {
            return 0;
        }
        let assets = shares * (self.assets + self.offset.min(1)) / (self.shares + self.offset);
        self.assets -= assets;
        self.shares -= shares;
        assets
    }
}
