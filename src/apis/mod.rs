use std::error;
use std::fmt;

#[derive(Debug, Clone)]
pub struct ResponseContent<T> {
    pub status: reqwest::StatusCode,
    pub content: String,
    pub entity: Option<T>,
}

#[derive(Debug)]
pub enum Error<T> {
    Reqwest(reqwest::Error),
    Serde(serde_json::Error),
    Io(std::io::Error),
    ResponseError(ResponseContent<T>),
}

impl <T> fmt::Display for Error<T> {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let (module, e) = match self {
            Error::Reqwest(e) => ("reqwest", e.to_string()),
            Error::Serde(e) => ("serde", e.to_string()),
            Error::Io(e) => ("IO", e.to_string()),
            Error::ResponseError(e) => ("response", format!("status code {}", e.status)),
        };
        write!(f, "error in {}: {}", module, e)
    }
}

impl <T: fmt::Debug> error::Error for Error<T> {
    fn source(&self) -> Option<&(dyn error::Error + 'static)> {
        Some(match self {
            Error::Reqwest(e) => e,
            Error::Serde(e) => e,
            Error::Io(e) => e,
            Error::ResponseError(_) => return None,
        })
    }
}

impl <T> From<reqwest::Error> for Error<T> {
    fn from(e: reqwest::Error) -> Self {
        Error::Reqwest(e)
    }
}

impl <T> From<serde_json::Error> for Error<T> {
    fn from(e: serde_json::Error) -> Self {
        Error::Serde(e)
    }
}

impl <T> From<std::io::Error> for Error<T> {
    fn from(e: std::io::Error) -> Self {
        Error::Io(e)
    }
}

pub fn urlencode<T: AsRef<str>>(s: T) -> String {
    ::url::form_urlencoded::byte_serialize(s.as_ref().as_bytes()).collect()
}

pub fn parse_deep_object(prefix: &str, value: &serde_json::Value) -> Vec<(String, String)> {
    if let serde_json::Value::Object(object) = value {
        let mut params = vec![];

        for (key, value) in object {
            match value {
                serde_json::Value::Object(_) => params.append(&mut parse_deep_object(
                    &format!("{}[{}]", prefix, key),
                    value,
                )),
                serde_json::Value::Array(array) => {
                    for (i, value) in array.iter().enumerate() {
                        params.append(&mut parse_deep_object(
                            &format!("{}[{}][{}]", prefix, key, i),
                            value,
                        ));
                    }
                },
                serde_json::Value::String(s) => params.push((format!("{}[{}]", prefix, key), s.clone())),
                _ => params.push((format!("{}[{}]", prefix, key), value.to_string())),
            }
        }

        return params;
    }

    unimplemented!("Only objects are supported with style=deepObject")
}

/// Internal use only
/// A content type supported by this client.
#[allow(dead_code)]
enum ContentType {
    Json,
    Text,
    Unsupported(String)
}

impl From<&str> for ContentType {
    fn from(content_type: &str) -> Self {
        if content_type.starts_with("application") && content_type.contains("json") {
            return Self::Json;
        } else if content_type.starts_with("text/plain") {
            return Self::Text;
        } else {
            return Self::Unsupported(content_type.to_string());
        }
    }
}

pub mod admin_auth_service;
pub mod admin_rbac_api_service;
pub mod admin_rbac_account_service;
pub mod admin_rbac_permission_service;
pub mod admin_rbac_role_service;
pub mod system_configuration_service;

pub mod configuration;

use std::sync::Arc;

pub trait Api {
    fn admin_auth_service(&self) -> &dyn admin_auth_service::AdminAuthService;
    fn admin_rbac_api_service(&self) -> &dyn admin_rbac_api_service::AdminRbacApiService;
    fn admin_rbac_account_service(&self) -> &dyn admin_rbac_account_service::AdminRbacAccountService;
    fn admin_rbac_permission_service(&self) -> &dyn admin_rbac_permission_service::AdminRbacPermissionService;
    fn admin_rbac_role_service(&self) -> &dyn admin_rbac_role_service::AdminRbacRoleService;
    fn system_configuration_service(&self) -> &dyn system_configuration_service::SystemConfigurationService;
}

pub struct ApiClient {
    admin_auth_service: Box<dyn admin_auth_service::AdminAuthService>,
    admin_rbac_api_service: Box<dyn admin_rbac_api_service::AdminRbacApiService>,
    admin_rbac_account_service: Box<dyn admin_rbac_account_service::AdminRbacAccountService>,
    admin_rbac_permission_service: Box<dyn admin_rbac_permission_service::AdminRbacPermissionService>,
    admin_rbac_role_service: Box<dyn admin_rbac_role_service::AdminRbacRoleService>,
    system_configuration_service: Box<dyn system_configuration_service::SystemConfigurationService>,
}

impl ApiClient {
    pub fn new(configuration: Arc<configuration::Configuration>) -> Self {
        Self {
            admin_auth_service: Box::new(admin_auth_service::AdminAuthServiceClient::new(configuration.clone())),
            admin_rbac_api_service: Box::new(admin_rbac_api_service::AdminRbacApiServiceClient::new(configuration.clone())),
            admin_rbac_account_service: Box::new(admin_rbac_account_service::AdminRbacAccountServiceClient::new(configuration.clone())),
            admin_rbac_permission_service: Box::new(admin_rbac_permission_service::AdminRbacPermissionServiceClient::new(configuration.clone())),
            admin_rbac_role_service: Box::new(admin_rbac_role_service::AdminRbacRoleServiceClient::new(configuration.clone())),
            system_configuration_service: Box::new(system_configuration_service::SystemConfigurationServiceClient::new(configuration.clone())),
        }
    }
}

impl Api for ApiClient {
    fn admin_auth_service(&self) -> &dyn admin_auth_service::AdminAuthService {
        self.admin_auth_service.as_ref()
    }
    fn admin_rbac_api_service(&self) -> &dyn admin_rbac_api_service::AdminRbacApiService {
        self.admin_rbac_api_service.as_ref()
    }
    fn admin_rbac_account_service(&self) -> &dyn admin_rbac_account_service::AdminRbacAccountService {
        self.admin_rbac_account_service.as_ref()
    }
    fn admin_rbac_permission_service(&self) -> &dyn admin_rbac_permission_service::AdminRbacPermissionService {
        self.admin_rbac_permission_service.as_ref()
    }
    fn admin_rbac_role_service(&self) -> &dyn admin_rbac_role_service::AdminRbacRoleService {
        self.admin_rbac_role_service.as_ref()
    }
    fn system_configuration_service(&self) -> &dyn system_configuration_service::SystemConfigurationService {
        self.system_configuration_service.as_ref()
    }
}


