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
    // `or` joins the next required term to the group of the previous one.
    let mut after_required = false;
    let mut joining = false;

    while !rest.is_empty() {
        let (excluded, unsigned) = match rest.strip_prefix('-') {
            Some(after) => (true, after),
            None => (false, rest),
        };

        let (term, after) = next_term(unsigned);

        match term {
            // A space already means `and`, so the word adds nothing.
            Some(Term::Word(word)) if !excluded && word.eq_ignore_ascii_case("and") => {}
            Some(Term::Word(word)) if !excluded && word.eq_ignore_ascii_case("or") => {
                joining = after_required;
            }
            Some(term) => {
                if excluded {
                    q.excluded.push(term);
                } else {
                    match q.required.last_mut() {
                        Some(group) if joining => group.push(term),
                        _ => q.required.push(vec![term]),
                    }
                }
                after_required = !excluded;
                joining = false;
            }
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
    #[case::or_joins_words("java or scala", vec![vec![Word("java"), Word("scala")]], vec![])]
    #[case::or_binds_tighter("rust java or scala", vec![vec![Word("rust")], vec![Word("java"), Word("scala")]], vec![])]
    #[case::or_chain("java or scala OR kotlin", vec![vec![Word("java"), Word("scala"), Word("kotlin")]], vec![])]
    #[case::or_joins_phrases(r#""team lead" or manager"#, vec![vec![Phrase("team lead"), Word("manager")]], vec![])]
    #[case::repeated_or("java or or scala", vec![vec![Word("java"), Word("scala")]], vec![])]
    #[case::dangling_or("or java or", vec![vec![Word("java")]], vec![])]
    #[case::quoted_or(r#"java "or" scala"#, vec![vec![Word("java")], vec![Phrase("or")], vec![Word("scala")]], vec![])]
    #[case::excluded_or("java -or", vec![vec![Word("java")]], vec![Word("or")])]
    #[case::or_before_exclusion("java or -php scala", vec![vec![Word("java")], vec![Word("scala")]], vec![Word("php")])]
    #[case::or_after_exclusion("java -php or scala", vec![vec![Word("java")], vec![Word("scala")]], vec![Word("php")])]
    #[case::and_is_ignored("java AND scala", vec![vec![Word("java")], vec![Word("scala")]], vec![])]
    #[case::repeated_and("java and and and scala", vec![vec![Word("java")], vec![Word("scala")]], vec![])]
    #[case::lone_and("and", vec![], vec![])]
    #[case::dangling_and("and java and", vec![vec![Word("java")]], vec![])]
    #[case::excluded_and("java -and", vec![vec![Word("java")]], vec![Word("and")])]
    #[case::and_before_exclusion("java and -php", vec![vec![Word("java")]], vec![Word("php")])]
    #[case::and_after_or("java or and scala", vec![vec![Word("java"), Word("scala")]], vec![])]
    #[case::and_before_or("java and or scala", vec![vec![Word("java"), Word("scala")]], vec![])]
    #[case::quoted_and(r#""and""#, vec![vec![Phrase("and")]], vec![])]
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
