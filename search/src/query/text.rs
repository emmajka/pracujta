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

enum Operator {
    And,
    Or,
    Not,
}

impl Operator {
    /// Operator words are uppercase only.
    fn from_word(word: &str) -> Option<Self> {
        match word {
            "AND" | "&&" => Some(Self::And),
            "OR" | "||" => Some(Self::Or),
            "NOT" => Some(Self::Not),
            _ => None,
        }
    }
}

pub fn parse(input: &str) -> TextQuery<'_> {
    let mut q = TextQuery::default();
    let mut rest = input.trim_start();
    // `OR` joins the next required term to the group of the previous one.
    let mut after_required = false;
    let mut joining = false;
    // `NOT` excludes the next term, as a leading `-` or `!` does.
    let mut negating = false;

    while !rest.is_empty() {
        let (excluded, unsigned) = match rest.strip_prefix(['-', '!']) {
            Some(after) => (true, after),
            None => (false, rest),
        };

        let (term, after) = next_term(unsigned);
        rest = after.trim_start();
        let Some(term) = term else { continue };

        // A quoted or excluded word is never an operator.
        let operator = match term {
            Term::Word(word) if !excluded => Operator::from_word(word),
            _ => None,
        };

        match operator {
            // A space already means `AND`, so the operator adds nothing.
            Some(Operator::And) => {}
            Some(Operator::Or) => joining = after_required,
            Some(Operator::Not) => negating = true,
            None => {
                // `take` returns the flag and resets it. It comes first, because
                // `||` would skip it for a term that already has a `-` or `!`.
                let excluded = std::mem::take(&mut negating) || excluded;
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
        }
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
    #[case::or_joins_words("java OR scala", vec![vec![Word("java"), Word("scala")]], vec![])]
    #[case::or_binds_tighter("rust java OR scala", vec![vec![Word("rust")], vec![Word("java"), Word("scala")]], vec![])]
    #[case::or_chain("java OR scala OR kotlin", vec![vec![Word("java"), Word("scala"), Word("kotlin")]], vec![])]
    #[case::or_joins_phrases(r#""team lead" OR manager"#, vec![vec![Phrase("team lead"), Word("manager")]], vec![])]
    #[case::repeated_or("java OR OR scala", vec![vec![Word("java"), Word("scala")]], vec![])]
    #[case::dangling_or("OR java OR", vec![vec![Word("java")]], vec![])]
    #[case::quoted_or(r#"java "OR" scala"#, vec![vec![Word("java")], vec![Phrase("OR")], vec![Word("scala")]], vec![])]
    #[case::excluded_or("java -OR", vec![vec![Word("java")]], vec![Word("OR")])]
    #[case::or_before_exclusion("java OR -php scala", vec![vec![Word("java")], vec![Word("scala")]], vec![Word("php")])]
    #[case::or_after_exclusion("java -php OR scala", vec![vec![Word("java")], vec![Word("scala")]], vec![Word("php")])]
    #[case::and_is_ignored("java AND scala", vec![vec![Word("java")], vec![Word("scala")]], vec![])]
    #[case::repeated_and("java AND AND AND scala", vec![vec![Word("java")], vec![Word("scala")]], vec![])]
    #[case::lone_and("AND", vec![], vec![])]
    #[case::dangling_and("AND java AND", vec![vec![Word("java")]], vec![])]
    #[case::excluded_and("java -AND", vec![vec![Word("java")]], vec![Word("AND")])]
    #[case::and_before_exclusion("java AND -php", vec![vec![Word("java")]], vec![Word("php")])]
    #[case::and_after_or("java OR AND scala", vec![vec![Word("java"), Word("scala")]], vec![])]
    #[case::and_before_or("java AND OR scala", vec![vec![Word("java"), Word("scala")]], vec![])]
    #[case::quoted_and(r#""AND""#, vec![vec![Phrase("AND")]], vec![])]
    #[case::not_excludes("java NOT php", vec![vec![Word("java")]], vec![Word("php")])]
    #[case::not_excludes_phrase(r#"java NOT "team lead""#, vec![vec![Word("java")]], vec![Phrase("team lead")])]
    #[case::not_applies_once("NOT php java", vec![vec![Word("java")]], vec![Word("php")])]
    #[case::not_with_minus("java NOT -php", vec![vec![Word("java")]], vec![Word("php")])]
    #[case::not_with_minus_applies_once("NOT -php java", vec![vec![Word("java")]], vec![Word("php")])]
    #[case::dangling_not("java NOT", vec![vec![Word("java")]], vec![])]
    #[case::quoted_not(r#""NOT" java"#, vec![vec![Phrase("NOT")], vec![Word("java")]], vec![])]
    #[case::excluded_not("java -NOT", vec![vec![Word("java")]], vec![Word("NOT")])]
    #[case::or_before_not("java OR NOT php scala", vec![vec![Word("java")], vec![Word("scala")]], vec![Word("php")])]
    #[case::double_ampersand("java && scala", vec![vec![Word("java")], vec![Word("scala")]], vec![])]
    #[case::double_pipe("java || scala", vec![vec![Word("java"), Word("scala")]], vec![])]
    #[case::symbols_mixed("rust && java || scala", vec![vec![Word("rust")], vec![Word("java"), Word("scala")]], vec![])]
    #[case::symbols_need_spaces("java||scala a&&b", vec![vec![Word("java||scala")], vec![Word("a&&b")]], vec![])]
    #[case::dangling_symbols("|| java &&", vec![vec![Word("java")]], vec![])]
    #[case::quoted_symbols(r#""&&" "||""#, vec![vec![Phrase("&&")], vec![Phrase("||")]], vec![])]
    #[case::excluded_symbols("java -&& -||", vec![vec![Word("java")]], vec![Word("&&"), Word("||")])]
    #[case::bang_excludes("java !php", vec![vec![Word("java")]], vec![Word("php")])]
    #[case::bang_excludes_phrase(r#"java !"team lead""#, vec![vec![Word("java")]], vec![Phrase("team lead")])]
    #[case::lone_bang("! java !", vec![vec![Word("java")]], vec![])]
    #[case::bang_inside_word("java! yahoo!jobs", vec![vec![Word("java!")], vec![Word("yahoo!jobs")]], vec![])]
    #[case::bang_in_quotes(r#""!java""#, vec![vec![Phrase("!java")]], vec![])]
    #[case::not_with_bang("NOT !php java", vec![vec![Word("java")]], vec![Word("php")])]
    #[case::lowercase_words(
        "a and b or c not d",
        vec![vec![Word("a")], vec![Word("and")], vec![Word("b")], vec![Word("or")], vec![Word("c")], vec![Word("not")], vec![Word("d")]],
        vec![]
    )]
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
        #[values("\"", "-", "-\"", "--", "!", "!\"", "\"\"\"", "é-\u{a0}\"é")] input: &str,
    ) {
        let _ = parse(input);
    }
}
