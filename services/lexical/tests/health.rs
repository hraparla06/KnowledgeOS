#[test]
fn lexical_component_reports_health() {
    assert_eq!(knowledgeos_lexical::health(), "ok");
}
