use pracujta_search::query::text::{Term, TextQuery};

fn main() {
    let q = TextQuery {
        required: vec![vec![Term::Word("java"), Term::Word("scala")]],
        excluded: vec![Term::Word("php")],
    };

    println!("{q:#?}")
}
