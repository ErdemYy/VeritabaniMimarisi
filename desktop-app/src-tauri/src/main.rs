// #![cfg_attr(
//     all(not(debug_assertions), target_os = "windows"),
//     windows_subsystem = "windows"
// )]

use tauri::{Manager, Emitter};
use tonic::Request;
use std::time::Duration;
use db_proto::database_service_client::DatabaseServiceClient;
use db_proto::{PutRequest, GetRequest, DeleteRequest, MetricsRequest, ScanRequest};

pub mod db_proto {
    tonic::include_proto!("proto"); 
}

#[tauri::command]
async fn db_put(key: String, value: String) -> Result<bool, String> {
    let mut client = DatabaseServiceClient::connect("http://127.0.0.1:50051")
        .await
        .map_err(|e| e.to_string())?;

    let request = Request::new(PutRequest {
        key: key.into_bytes(),
        value: value.into_bytes(),
    });

    let response = client.put(request).await.map_err(|e| e.to_string())?;
    Ok(response.into_inner().success)
}

#[tauri::command]
async fn db_get(key: String) -> Result<String, String> {
    let mut client = DatabaseServiceClient::connect("http://127.0.0.1:50051")
        .await
        .map_err(|e| e.to_string())?;

    let request = Request::new(GetRequest {
        key: key.into_bytes(),
    });

    let response = client.get(request).await.map_err(|e| e.to_string())?;
    let value_str = String::from_utf8(response.into_inner().value).unwrap_or_default();
    Ok(value_str)
}

#[tauri::command]
async fn db_delete(key: String) -> Result<bool, String> {
    let mut client = DatabaseServiceClient::connect("http://127.0.0.1:50051")
        .await
        .map_err(|e| e.to_string())?;

    let request = Request::new(DeleteRequest {
        key: key.into_bytes(),
    });

    let response = client.delete(request).await.map_err(|e| e.to_string())?;
    Ok(response.into_inner().success)
}

#[tauri::command]
async fn db_scan(prefix: String) -> Result<Vec<serde_json::Value>, String> {
    let mut client = DatabaseServiceClient::connect("http://127.0.0.1:50051")
        .await
        .map_err(|e| e.to_string())?;

    let request = tonic::Request::new(ScanRequest { prefix });
    let response = client.scan(request).await.map_err(|e| e.to_string())?;
    
    let mut results = Vec::new();
    for pair in response.into_inner().pairs {
        let k = String::from_utf8(pair.key).unwrap_or_default();
        let v = String::from_utf8(pair.value).unwrap_or_default();
        results.push(serde_json::json!({ "key": k, "value": v }));
    }
    
    Ok(results)
}

#[tokio::main]
async fn main() {
    tauri::Builder::default()
        .setup(|app| {
            let app_handle = app.handle().clone();
            
            tauri::async_runtime::spawn(async move {
                tokio::time::sleep(Duration::from_secs(1)).await;
                
                let client_res = DatabaseServiceClient::connect("http://127.0.0.1:50051").await;
                
                if let Ok(mut client) = client_res {
                    let request = Request::new(MetricsRequest {});
                    if let Ok(response) = client.stream_metrics(request).await {
                        let mut stream = response.into_inner();
                        
                        while let Ok(Some(metrics)) = stream.message().await {
                            let payload = serde_json::json!({
                                "cpuUsage": metrics.cpu_usage_percent,
                                "ramUsage": metrics.ram_usage_mb,
                                "totalKeys": metrics.total_keys,
                            });
                            
                            let _ = app_handle.emit("metrics_update", payload);
                        }
                    }
                }
            });

            Ok(())
        })
        .plugin(tauri_plugin_opener::init())
        .invoke_handler(tauri::generate_handler![db_put, db_get, db_delete, db_scan])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
