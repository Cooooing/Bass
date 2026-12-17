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
pub mod notification_email_announcement_admin_service;
pub mod notification_email_delivery_admin_service;
pub mod notification_email_template_admin_service;
pub mod notification_lark_webhook_delivery_admin_service;
pub mod notification_lark_webhook_template_admin_service;
pub mod notification_rule_admin_service;
pub mod notification_station_announcement_admin_service;
pub mod notification_station_delivery_admin_service;
pub mod notification_station_template_admin_service;
pub mod notification_tencent_sms_delivery_admin_service;
pub mod notification_tencent_sms_template_admin_service;
pub mod scheduler_delayed_task_admin_service;
pub mod scheduler_scheduled_task_admin_service;
pub mod system_configuration_service;

pub mod configuration;

use std::sync::Arc;

pub trait Api {
    fn admin_auth_service(&self) -> &dyn admin_auth_service::AdminAuthService;
    fn admin_rbac_api_service(&self) -> &dyn admin_rbac_api_service::AdminRbacApiService;
    fn admin_rbac_account_service(&self) -> &dyn admin_rbac_account_service::AdminRbacAccountService;
    fn admin_rbac_permission_service(&self) -> &dyn admin_rbac_permission_service::AdminRbacPermissionService;
    fn admin_rbac_role_service(&self) -> &dyn admin_rbac_role_service::AdminRbacRoleService;
    fn notification_email_announcement_admin_service(&self) -> &dyn notification_email_announcement_admin_service::NotificationEmailAnnouncementAdminService;
    fn notification_email_delivery_admin_service(&self) -> &dyn notification_email_delivery_admin_service::NotificationEmailDeliveryAdminService;
    fn notification_email_template_admin_service(&self) -> &dyn notification_email_template_admin_service::NotificationEmailTemplateAdminService;
    fn notification_lark_webhook_delivery_admin_service(&self) -> &dyn notification_lark_webhook_delivery_admin_service::NotificationLarkWebhookDeliveryAdminService;
    fn notification_lark_webhook_template_admin_service(&self) -> &dyn notification_lark_webhook_template_admin_service::NotificationLarkWebhookTemplateAdminService;
    fn notification_rule_admin_service(&self) -> &dyn notification_rule_admin_service::NotificationRuleAdminService;
    fn notification_station_announcement_admin_service(&self) -> &dyn notification_station_announcement_admin_service::NotificationStationAnnouncementAdminService;
    fn notification_station_delivery_admin_service(&self) -> &dyn notification_station_delivery_admin_service::NotificationStationDeliveryAdminService;
    fn notification_station_template_admin_service(&self) -> &dyn notification_station_template_admin_service::NotificationStationTemplateAdminService;
    fn notification_tencent_sms_delivery_admin_service(&self) -> &dyn notification_tencent_sms_delivery_admin_service::NotificationTencentSmsDeliveryAdminService;
    fn notification_tencent_sms_template_admin_service(&self) -> &dyn notification_tencent_sms_template_admin_service::NotificationTencentSmsTemplateAdminService;
    fn scheduler_delayed_task_admin_service(&self) -> &dyn scheduler_delayed_task_admin_service::SchedulerDelayedTaskAdminService;
    fn scheduler_scheduled_task_admin_service(&self) -> &dyn scheduler_scheduled_task_admin_service::SchedulerScheduledTaskAdminService;
    fn system_configuration_service(&self) -> &dyn system_configuration_service::SystemConfigurationService;
}

pub struct ApiClient {
    admin_auth_service: Box<dyn admin_auth_service::AdminAuthService>,
    admin_rbac_api_service: Box<dyn admin_rbac_api_service::AdminRbacApiService>,
    admin_rbac_account_service: Box<dyn admin_rbac_account_service::AdminRbacAccountService>,
    admin_rbac_permission_service: Box<dyn admin_rbac_permission_service::AdminRbacPermissionService>,
    admin_rbac_role_service: Box<dyn admin_rbac_role_service::AdminRbacRoleService>,
    notification_email_announcement_admin_service: Box<dyn notification_email_announcement_admin_service::NotificationEmailAnnouncementAdminService>,
    notification_email_delivery_admin_service: Box<dyn notification_email_delivery_admin_service::NotificationEmailDeliveryAdminService>,
    notification_email_template_admin_service: Box<dyn notification_email_template_admin_service::NotificationEmailTemplateAdminService>,
    notification_lark_webhook_delivery_admin_service: Box<dyn notification_lark_webhook_delivery_admin_service::NotificationLarkWebhookDeliveryAdminService>,
    notification_lark_webhook_template_admin_service: Box<dyn notification_lark_webhook_template_admin_service::NotificationLarkWebhookTemplateAdminService>,
    notification_rule_admin_service: Box<dyn notification_rule_admin_service::NotificationRuleAdminService>,
    notification_station_announcement_admin_service: Box<dyn notification_station_announcement_admin_service::NotificationStationAnnouncementAdminService>,
    notification_station_delivery_admin_service: Box<dyn notification_station_delivery_admin_service::NotificationStationDeliveryAdminService>,
    notification_station_template_admin_service: Box<dyn notification_station_template_admin_service::NotificationStationTemplateAdminService>,
    notification_tencent_sms_delivery_admin_service: Box<dyn notification_tencent_sms_delivery_admin_service::NotificationTencentSmsDeliveryAdminService>,
    notification_tencent_sms_template_admin_service: Box<dyn notification_tencent_sms_template_admin_service::NotificationTencentSmsTemplateAdminService>,
    scheduler_delayed_task_admin_service: Box<dyn scheduler_delayed_task_admin_service::SchedulerDelayedTaskAdminService>,
    scheduler_scheduled_task_admin_service: Box<dyn scheduler_scheduled_task_admin_service::SchedulerScheduledTaskAdminService>,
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
            notification_email_announcement_admin_service: Box::new(notification_email_announcement_admin_service::NotificationEmailAnnouncementAdminServiceClient::new(configuration.clone())),
            notification_email_delivery_admin_service: Box::new(notification_email_delivery_admin_service::NotificationEmailDeliveryAdminServiceClient::new(configuration.clone())),
            notification_email_template_admin_service: Box::new(notification_email_template_admin_service::NotificationEmailTemplateAdminServiceClient::new(configuration.clone())),
            notification_lark_webhook_delivery_admin_service: Box::new(notification_lark_webhook_delivery_admin_service::NotificationLarkWebhookDeliveryAdminServiceClient::new(configuration.clone())),
            notification_lark_webhook_template_admin_service: Box::new(notification_lark_webhook_template_admin_service::NotificationLarkWebhookTemplateAdminServiceClient::new(configuration.clone())),
            notification_rule_admin_service: Box::new(notification_rule_admin_service::NotificationRuleAdminServiceClient::new(configuration.clone())),
            notification_station_announcement_admin_service: Box::new(notification_station_announcement_admin_service::NotificationStationAnnouncementAdminServiceClient::new(configuration.clone())),
            notification_station_delivery_admin_service: Box::new(notification_station_delivery_admin_service::NotificationStationDeliveryAdminServiceClient::new(configuration.clone())),
            notification_station_template_admin_service: Box::new(notification_station_template_admin_service::NotificationStationTemplateAdminServiceClient::new(configuration.clone())),
            notification_tencent_sms_delivery_admin_service: Box::new(notification_tencent_sms_delivery_admin_service::NotificationTencentSmsDeliveryAdminServiceClient::new(configuration.clone())),
            notification_tencent_sms_template_admin_service: Box::new(notification_tencent_sms_template_admin_service::NotificationTencentSmsTemplateAdminServiceClient::new(configuration.clone())),
            scheduler_delayed_task_admin_service: Box::new(scheduler_delayed_task_admin_service::SchedulerDelayedTaskAdminServiceClient::new(configuration.clone())),
            scheduler_scheduled_task_admin_service: Box::new(scheduler_scheduled_task_admin_service::SchedulerScheduledTaskAdminServiceClient::new(configuration.clone())),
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
    fn notification_email_announcement_admin_service(&self) -> &dyn notification_email_announcement_admin_service::NotificationEmailAnnouncementAdminService {
        self.notification_email_announcement_admin_service.as_ref()
    }
    fn notification_email_delivery_admin_service(&self) -> &dyn notification_email_delivery_admin_service::NotificationEmailDeliveryAdminService {
        self.notification_email_delivery_admin_service.as_ref()
    }
    fn notification_email_template_admin_service(&self) -> &dyn notification_email_template_admin_service::NotificationEmailTemplateAdminService {
        self.notification_email_template_admin_service.as_ref()
    }
    fn notification_lark_webhook_delivery_admin_service(&self) -> &dyn notification_lark_webhook_delivery_admin_service::NotificationLarkWebhookDeliveryAdminService {
        self.notification_lark_webhook_delivery_admin_service.as_ref()
    }
    fn notification_lark_webhook_template_admin_service(&self) -> &dyn notification_lark_webhook_template_admin_service::NotificationLarkWebhookTemplateAdminService {
        self.notification_lark_webhook_template_admin_service.as_ref()
    }
    fn notification_rule_admin_service(&self) -> &dyn notification_rule_admin_service::NotificationRuleAdminService {
        self.notification_rule_admin_service.as_ref()
    }
    fn notification_station_announcement_admin_service(&self) -> &dyn notification_station_announcement_admin_service::NotificationStationAnnouncementAdminService {
        self.notification_station_announcement_admin_service.as_ref()
    }
    fn notification_station_delivery_admin_service(&self) -> &dyn notification_station_delivery_admin_service::NotificationStationDeliveryAdminService {
        self.notification_station_delivery_admin_service.as_ref()
    }
    fn notification_station_template_admin_service(&self) -> &dyn notification_station_template_admin_service::NotificationStationTemplateAdminService {
        self.notification_station_template_admin_service.as_ref()
    }
    fn notification_tencent_sms_delivery_admin_service(&self) -> &dyn notification_tencent_sms_delivery_admin_service::NotificationTencentSmsDeliveryAdminService {
        self.notification_tencent_sms_delivery_admin_service.as_ref()
    }
    fn notification_tencent_sms_template_admin_service(&self) -> &dyn notification_tencent_sms_template_admin_service::NotificationTencentSmsTemplateAdminService {
        self.notification_tencent_sms_template_admin_service.as_ref()
    }
    fn scheduler_delayed_task_admin_service(&self) -> &dyn scheduler_delayed_task_admin_service::SchedulerDelayedTaskAdminService {
        self.scheduler_delayed_task_admin_service.as_ref()
    }
    fn scheduler_scheduled_task_admin_service(&self) -> &dyn scheduler_scheduled_task_admin_service::SchedulerScheduledTaskAdminService {
        self.scheduler_scheduled_task_admin_service.as_ref()
    }
    fn system_configuration_service(&self) -> &dyn system_configuration_service::SystemConfigurationService {
        self.system_configuration_service.as_ref()
    }
}


