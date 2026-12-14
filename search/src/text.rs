#[derive(Debug, PartialEq)]
pub enum Term<'a> {
    Word(&'a str),
    Phrase(&'a str),
}

#[derive(Debug, Default, PartialEq)]
pub struct TextQuery<'a> {
    /// every group must match, a group matches when any of its terms does.
    pub required: Vec<Vec<Term<'a>>>,
    pub excluded: Vec<Term<'a>>,
}

impl TextQuery<'_> {
    pub fn is_empty(&self) -> bool {
        self.required.is_empty() && self.excluded.is_empty()
    }
}

pub fn parse(input: &str) -> TextQuery<'_> {
    let mut q = TextQuery::default();
    let mut rest = input.trim_start();

    while !rest.is_empty() {
        let (excluded, unsigned) = match rest.strip_prefix('-') {
            Some(after) => (true, after),
            None => (false, rest),
        };

        let (term, after) = next_term(unsigned);

        match term {
            Some(term) if excluded => q.excluded.push(term),
            Some(term) => q.required.push(vec![term]),
            None => {}
        }

        rest = after.trim_start();
    }

    q
}

fn next_term(input: &str) -> (Option<Term<'_>>, &str) {
    if let Some(quoted) = input.strip_prefix('"') {
        let (phrase, after) = quoted.split_once('"').unwrap_or((quoted, ""));
        let phrase = phrase.trim();

        ((!phrase.is_empty()).then_some(Term::Phrase(phrase)), after)
    } else {
        let end = input
            .find(|c: char| c.is_whitespace() || c == '"')
            .unwrap_or(input.len());
        let (word, after) = input.split_at(end);

        ((!word.is_empty()).then_some(Term::Word(word)), after)
    }
}

#[cfg(test)]
mod tests {
    use rstest::rstest;

    use super::Term::{self, Phrase, Word};
    use super::{TextQuery, parse};

    #[rstest]
    #[case::nothing(vec![], vec![], true)]
    #[case::required_only(vec![vec![Word("java")]], vec![], false)]
    #[case::excluded_only(vec![], vec![Word("php")], false)]
    fn is_empty(
        #[case] required: Vec<Vec<Term>>,
        #[case] excluded: Vec<Term>,
        #[case] expected: bool,
    ) {
        // Given
        let query = TextQuery { required, excluded };

        // When
        let actual = query.is_empty();

        // Then
        assert_eq!(expected, actual);
    }

    #[rstest]
    #[case::empty("", vec![], vec![])]
    #[case::blank("  \t ", vec![], vec![])]
    #[case::words("  java   spring ", vec![vec![Word("java")], vec![Word("spring")]], vec![])]
    #[case::punctuation(
        "c++ .net full-stack",
        vec![vec![Word("c++")], vec![Word(".net")], vec![Word("full-stack")]],
        vec![]
    )]
    #[case::phrase(r#""team lead" java"#, vec![vec![Phrase("team lead")], vec![Word("java")]], vec![])]
    #[case::quote_ends_word(r#"java"team lead""#, vec![vec![Word("java")], vec![Phrase("team lead")]], vec![])]
    #[case::unclosed_quote(r#""team lead"#, vec![vec![Phrase("team lead")]], vec![])]
    #[case::trimmed_phrase(r#"" team lead ""#, vec![vec![Phrase("team lead")]], vec![])]
    #[case::empty_phrases(r#""" "  " -"" ""#, vec![], vec![])]
    #[case::exclusions(
        r#"java -php -"team lead""#,
        vec![vec![Word("java")]],
        vec![Word("php"), Phrase("team lead")]
    )]
    #[case::lone_minus("- java -", vec![vec![Word("java")]], vec![])]
    #[case::minus_in_quotes(r#"" -java ""#, vec![vec![Phrase("-java")]], vec![])]
    fn parses(#[case] input: &str, #[case] required: Vec<Vec<Term>>, #[case] excluded: Vec<Term>) {
        // Given
        let expected = TextQuery { required, excluded };

        // When
        let actual = parse(input);

        // Then
        assert_eq!(expected, actual);
    }

    #[rstest]
    fn odd_input_does_not_panic(
        #[values("\"", "-", "-\"", "--", "\"\"\"", "é-\u{a0}\"é")] input: &str,
    ) {
        let _ = parse(input);
    }
}
