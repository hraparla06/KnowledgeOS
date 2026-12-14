use std::{env, error::Error, io, path::PathBuf};

use tantivy::{
    collector::TopDocs,
    doc,
    query::QueryParser,
    schema::{Schema, Value, STORED, TEXT},
    Index, TantivyDocument,
};

fn main() -> Result<(), Box<dyn Error>> {
    let directory = PathBuf::from(
        env::args_os()
            .nth(1)
            .ok_or_else(|| io::Error::other("provide an empty index directory"))?,
    );
    if directory.read_dir()?.next().is_some() {
        return Err(io::Error::other("index directory must be empty").into());
    }

    let mut schema = Schema::builder();
    let body = schema.add_text_field("body", TEXT | STORED);
    {
        let index = Index::create_in_dir(&directory, schema.build())?;
        let mut writer = index.writer(50_000_000)?;
        writer.add_document(doc!(body => "knowledge knowledge knowledge"))?;
        writer.add_document(doc!(body => "knowledge engine indexing"))?;
        writer.add_document(doc!(body => "unrelated terms only"))?;
        writer.commit()?;
    }

    let index = Index::open_in_dir(&directory)?;
    let reader = index.reader()?;
    let searcher = reader.searcher();
    let query = QueryParser::for_index(&index, vec![body]).parse_query("knowledge")?;
    let hits = searcher.search(&query, &TopDocs::with_limit(3))?;
    assert_eq!(hits.len(), 2);
    assert!(hits[0].0 > hits[1].0);
    let top: TantivyDocument = searcher.doc(hits[0].1)?;
    assert_eq!(
        top.get_first(body).and_then(|value| value.as_str()),
        Some("knowledge knowledge knowledge")
    );

    println!("Tantivy reopened the index and returned the expected BM25 ranking.");
    Ok(())
}
