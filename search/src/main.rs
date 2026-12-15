use pracujta_search::http::router_v1;
use tokio::net::TcpListener;

#[tokio::main]
async fn main() -> std::io::Result<()> {
    let listener = TcpListener::bind("127.0.0.1:8080").await?;

    axum::serve(listener, router_v1()).await
}
