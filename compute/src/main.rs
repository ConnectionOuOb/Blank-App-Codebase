use blank_compute::{sample_field, ComputeError, FieldRequest};
use serde::Serialize;
use std::env;
use std::io::Read;
use tiny_http::{Header, Method, Request, Response, Server, StatusCode};

const MAX_BODY: usize = 16 * 1024;

#[derive(Serialize)]
struct ErrorBody {
    error: ErrorDetail,
}

#[derive(Serialize)]
struct ErrorDetail {
    code: String,
    message: String,
}

fn main() {
    let bind = env::var("COMPUTE_BIND").unwrap_or_else(|_| "127.0.0.1:8090".to_string());
    let token = env::var("COMPUTE_TOKEN").unwrap_or_default();
    if token.is_empty() {
        eprintln!("COMPUTE_TOKEN is required");
        std::process::exit(1);
    }
    if !bind.starts_with("127.0.0.1:") && !bind.starts_with("[::1]:") {
        eprintln!("COMPUTE_BIND must be a loopback address");
        std::process::exit(1);
    }

    let server = Server::http(&bind).unwrap_or_else(|err| {
        eprintln!("bind {bind}: {err}");
        std::process::exit(1);
    });
    eprintln!("blank-compute listening on {bind}");

    for request in server.incoming_requests() {
        handle(request, &token);
    }
}

fn handle(mut request: Request, token: &str) {
    let method = request.method().clone();
    let url = request.url().to_string();

    if method == Method::Get && (url == "/healthz" || url == "/healthz/") {
        respond_json(request, 200, &serde_json::json!({"status": "ok"}));
        return;
    }

    if method == Method::Post && (url == "/compute" || url == "/compute/") {
        if !token_ok(&request, token) {
            respond_error(request, 401, "UNAUTHORIZED", "missing or invalid compute token");
            return;
        }
        match read_json::<FieldRequest>(&mut request) {
            Ok(body) => match sample_field(&body) {
                Ok(scene) => respond_json(request, 200, &scene),
                Err(err) => respond_compute_error(request, err),
            },
            Err(message) => respond_error(request, 400, "INVALID_JSON", &message),
        }
        return;
    }

    respond_error(request, 404, "NOT_FOUND", "unknown route");
}

fn token_ok(request: &Request, expected: &str) -> bool {
    let provided = request
        .headers()
        .iter()
        .find(|header| header.field.equiv("X-Compute-Token"))
        .map(|header| header.value.as_str())
        .unwrap_or("");
    constant_time_eq(provided.as_bytes(), expected.as_bytes())
}

fn constant_time_eq(left: &[u8], right: &[u8]) -> bool {
    if left.len() != right.len() {
        return false;
    }
    let mut diff = 0u8;
    for (a, b) in left.iter().zip(right.iter()) {
        diff |= a ^ b;
    }
    diff == 0
}

fn read_json<T: serde::de::DeserializeOwned>(request: &mut Request) -> Result<T, String> {
    let mut buf = Vec::new();
    request
        .as_reader()
        .take((MAX_BODY as u64) + 1)
        .read_to_end(&mut buf)
        .map_err(|err| err.to_string())?;
    if buf.len() > MAX_BODY {
        return Err("request body exceeds 16 KiB".to_string());
    }
    serde_json::from_slice(&buf).map_err(|err| err.to_string())
}

fn respond_compute_error(request: Request, err: ComputeError) {
    respond_error(request, 400, err.code(), err.message());
}

fn respond_error(request: Request, status: u16, code: &str, message: &str) {
    respond_json(
        request,
        status,
        &ErrorBody {
            error: ErrorDetail {
                code: code.to_string(),
                message: message.to_string(),
            },
        },
    );
}

fn respond_json<T: Serialize>(request: Request, status: u16, body: &T) {
    let payload = serde_json::to_vec(body).unwrap_or_else(|_| b"{\"error\":{\"code\":\"ENCODE\",\"message\":\"encode failed\"}}".to_vec());
    let mut response = Response::from_data(payload).with_status_code(StatusCode(status));
    response.add_header(Header::from_bytes("Content-Type", "application/json").unwrap());
    response.add_header(Header::from_bytes("X-Content-Type-Options", "nosniff").unwrap());
    let _ = request.respond(response);
}
