use share_inflation::Pool;

const VICTIM: u128 = 10_000;

/// The attacker owns one share, donates, and the next deposit rounds to nothing.
fn attack(mut pool: Pool) -> (u128, u128, u128) {
    let mine = pool.deposit(1);
    pool.donate(VICTIM);
    let theirs = pool.deposit(VICTIM);
    let taken = pool.redeem(mine);
    let left = pool.redeem(theirs);
    (theirs, taken, left)
}

#[test]
fn first_depositor_takes_the_second_deposit() {
    let (theirs, taken, left) = attack(Pool::default());
    assert_eq!((theirs, left), (0, 0), "the victim got shares");
    assert_eq!(taken, 1 + 2 * VICTIM, "the attacker spent 1 + {VICTIM} and got back {taken}");
}

#[test]
fn an_offset_makes_the_attack_a_loss() {
    let (_, taken, left) = attack(Pool::with_offset(1_000));
    assert!(taken < 1 + VICTIM, "the attacker still gains");
    assert!(left >= VICTIM * 99 / 100, "the victim lost more than one percent: {left}");
}
