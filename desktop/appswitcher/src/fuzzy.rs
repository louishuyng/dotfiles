use objc2_foundation::NSString;

#[derive(Debug, PartialEq)]
pub struct Match {
    pub score: i64,
    /// Indices into [`characters`] of the matched text.
    pub hits: Vec<usize>,
}

/// Greedy subsequence match (shortcut: first hit wins, not best alignment; fine for app names).
pub fn fuzzy_match(query: &str, text: &str) -> Option<Match> {
    let query: Vec<String> = characters(&composed(&query.to_lowercase()))
        .into_iter()
        .filter(|c| c != " ")
        .collect();
    let mut hits: Vec<usize> = Vec::with_capacity(query.len());
    if query.is_empty() {
        return Some(Match { score: 0, hits });
    }
    let text: Vec<String> = characters(&composed(text))
        .iter()
        .map(|c| c.to_lowercase())
        .collect();

    let mut score = 0;
    for (i, c) in text.iter().enumerate() {
        if query.get(hits.len()) != Some(c) {
            continue;
        }
        score += 1;
        if i > 0 && hits.last() == Some(&(i - 1)) {
            score += 5;
        }
        if i == 0 || matches!(text[i - 1].as_str(), " " | "-" | "." | "_") {
            score += 8;
        }
        hits.push(i);
    }
    (hits.len() == query.len()).then(|| Match {
        score: score * 10 - text.len() as i64,
        hits,
    })
}

/// Splits text into the characters a reader sees, so an accent or emoji counts once.
pub fn characters(text: &str) -> Vec<String> {
    if text.is_ascii() {
        return text.chars().map(String::from).collect();
    }
    let text = NSString::from_str(text);
    let mut out = Vec::new();
    let mut at = 0;
    while at < text.length() {
        let range = text.rangeOfComposedCharacterSequenceAtIndex(at);
        out.push(text.substringWithRange(range).to_string());
        at = range.location + range.length;
    }
    out
}

/// File names can store an accent as its own code point; composing makes equal names compare equal.
pub fn composed(text: &str) -> String {
    if text.is_ascii() {
        return text.to_owned();
    }
    NSString::from_str(text)
        .precomposedStringWithCanonicalMapping()
        .to_string()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn hits(query: &str, text: &str) -> Option<Vec<usize>> {
        fuzzy_match(query, text).map(|m| m.hits)
    }

    #[test]
    fn empty_query_matches_everything() {
        assert_eq!(fuzzy_match("", "Safari").unwrap().score, 0);
        assert_eq!(fuzzy_match("  ", "Safari").unwrap().score, 0);
    }

    #[test]
    fn matches_a_subsequence() {
        assert_eq!(hits("sfr", "Safari"), Some(vec![0, 2, 4]));
        assert_eq!(hits("xyz", "Safari"), None);
    }

    #[test]
    fn is_greedy_not_optimal() {
        assert_eq!(hits("VS", "Visual Studio Code"), Some(vec![0, 2]));
    }

    #[test]
    fn consecutive_hits_score_higher() {
        let score = |text| fuzzy_match("gh", text).map_or(i64::MIN, |m| m.score);
        assert!(score("Ghostty") > score("Google Chrome"));
    }

    #[test]
    fn scores_word_starts_runs_and_length() {
        assert_eq!(fuzzy_match("vsc", "Visual Studio Code").unwrap().score, 172);
        assert_eq!(fuzzy_match("gh", "Ghostty").unwrap().score, 143);
    }

    #[test]
    fn accents_match_in_either_unicode_form() {
        assert_eq!(hits("é", "Cafe\u{301}"), Some(vec![3]));
        assert_eq!(hits("e\u{301}p", "Rosé Pine"), Some(vec![3, 5]));
        assert_eq!(characters("Cafe\u{301}!").len(), 5);
    }
}
