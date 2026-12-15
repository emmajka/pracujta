use crate::query::text::parse;
use axum::Router;
use axum::http::StatusCode;
use axum::routing::post;

pub fn router_v1() -> Router {
    Router::new().route("/v1/search", post(search))
}

async fn search(body: String) -> StatusCode {
    let q = parse(&body);

    println!("{q:#?}");

    StatusCode::OK
}

#[cfg(test)]
mod tests {
    use axum::body::Body;
    use axum::http::{Method, Request, StatusCode, header};
    use rstest::rstest;
    use tower::ServiceExt;

    use super::router_v1;

    async fn send(method: Method, body: &'static str) -> StatusCode {
        let request = Request::builder()
            .method(method)
            .uri("/v1/search")
            .header(header::CONTENT_TYPE, "text/plain")
            .body(Body::from(body))
            .unwrap();

        router_v1().oneshot(request).await.unwrap().status()
    }

    #[rstest]
    #[case::words("java scala")]
    #[case::operators("java OR scala -php")]
    #[case::phrase("\"team lead\"")]
    #[case::empty("")]
    #[case::only_spaces("   ")]
    #[case::unclosed_quote("\"java")]
    #[tokio::test]
    async fn accepts_any_text(#[case] body: &'static str) {
        assert_eq!(StatusCode::OK, send(Method::POST, body).await);
    }

    #[tokio::test]
    async fn get_is_not_allowed() {
        assert_eq!(StatusCode::METHOD_NOT_ALLOWED, send(Method::GET, "").await);
    }
}
