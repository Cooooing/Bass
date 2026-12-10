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

pub mod account_service;
pub mod article_search_service;
pub mod article_service;
pub mod asset_service;
pub mod auth_service;
pub mod badge_service;
pub mod comment_service;
pub mod domain_service;
pub mod emoji_service;
pub mod global_chat_service;
pub mod holiday_service;
pub mod liveness_service;
pub mod location_service;
pub mod moonbreeze_service;
pub mod notification_service;
pub mod otp_service;
pub mod postscript_service;
pub mod preferences_service;
pub mod privacy_setting_service;
pub mod private_chat_service;
pub mod realtime_service;
pub mod relation_service;
pub mod system_configuration_service;
pub mod tag_service;

pub mod configuration;

use std::sync::Arc;

pub trait Api {
    fn account_service(&self) -> &dyn account_service::AccountService;
    fn article_search_service(&self) -> &dyn article_search_service::ArticleSearchService;
    fn article_service(&self) -> &dyn article_service::ArticleService;
    fn asset_service(&self) -> &dyn asset_service::AssetService;
    fn auth_service(&self) -> &dyn auth_service::AuthService;
    fn badge_service(&self) -> &dyn badge_service::BadgeService;
    fn comment_service(&self) -> &dyn comment_service::CommentService;
    fn domain_service(&self) -> &dyn domain_service::DomainService;
    fn emoji_service(&self) -> &dyn emoji_service::EmojiService;
    fn global_chat_service(&self) -> &dyn global_chat_service::GlobalChatService;
    fn holiday_service(&self) -> &dyn holiday_service::HolidayService;
    fn liveness_service(&self) -> &dyn liveness_service::LivenessService;
    fn location_service(&self) -> &dyn location_service::LocationService;
    fn moonbreeze_service(&self) -> &dyn moonbreeze_service::MoonbreezeService;
    fn notification_service(&self) -> &dyn notification_service::NotificationService;
    fn otp_service(&self) -> &dyn otp_service::OtpService;
    fn postscript_service(&self) -> &dyn postscript_service::PostscriptService;
    fn preferences_service(&self) -> &dyn preferences_service::PreferencesService;
    fn privacy_setting_service(&self) -> &dyn privacy_setting_service::PrivacySettingService;
    fn private_chat_service(&self) -> &dyn private_chat_service::PrivateChatService;
    fn realtime_service(&self) -> &dyn realtime_service::RealtimeService;
    fn relation_service(&self) -> &dyn relation_service::RelationService;
    fn system_configuration_service(&self) -> &dyn system_configuration_service::SystemConfigurationService;
    fn tag_service(&self) -> &dyn tag_service::TagService;
}

pub struct ApiClient {
    account_service: Box<dyn account_service::AccountService>,
    article_search_service: Box<dyn article_search_service::ArticleSearchService>,
    article_service: Box<dyn article_service::ArticleService>,
    asset_service: Box<dyn asset_service::AssetService>,
    auth_service: Box<dyn auth_service::AuthService>,
    badge_service: Box<dyn badge_service::BadgeService>,
    comment_service: Box<dyn comment_service::CommentService>,
    domain_service: Box<dyn domain_service::DomainService>,
    emoji_service: Box<dyn emoji_service::EmojiService>,
    global_chat_service: Box<dyn global_chat_service::GlobalChatService>,
    holiday_service: Box<dyn holiday_service::HolidayService>,
    liveness_service: Box<dyn liveness_service::LivenessService>,
    location_service: Box<dyn location_service::LocationService>,
    moonbreeze_service: Box<dyn moonbreeze_service::MoonbreezeService>,
    notification_service: Box<dyn notification_service::NotificationService>,
    otp_service: Box<dyn otp_service::OtpService>,
    postscript_service: Box<dyn postscript_service::PostscriptService>,
    preferences_service: Box<dyn preferences_service::PreferencesService>,
    privacy_setting_service: Box<dyn privacy_setting_service::PrivacySettingService>,
    private_chat_service: Box<dyn private_chat_service::PrivateChatService>,
    realtime_service: Box<dyn realtime_service::RealtimeService>,
    relation_service: Box<dyn relation_service::RelationService>,
    system_configuration_service: Box<dyn system_configuration_service::SystemConfigurationService>,
    tag_service: Box<dyn tag_service::TagService>,
}

impl ApiClient {
    pub fn new(configuration: Arc<configuration::Configuration>) -> Self {
        Self {
            account_service: Box::new(account_service::AccountServiceClient::new(configuration.clone())),
            article_search_service: Box::new(article_search_service::ArticleSearchServiceClient::new(configuration.clone())),
            article_service: Box::new(article_service::ArticleServiceClient::new(configuration.clone())),
            asset_service: Box::new(asset_service::AssetServiceClient::new(configuration.clone())),
            auth_service: Box::new(auth_service::AuthServiceClient::new(configuration.clone())),
            badge_service: Box::new(badge_service::BadgeServiceClient::new(configuration.clone())),
            comment_service: Box::new(comment_service::CommentServiceClient::new(configuration.clone())),
            domain_service: Box::new(domain_service::DomainServiceClient::new(configuration.clone())),
            emoji_service: Box::new(emoji_service::EmojiServiceClient::new(configuration.clone())),
            global_chat_service: Box::new(global_chat_service::GlobalChatServiceClient::new(configuration.clone())),
            holiday_service: Box::new(holiday_service::HolidayServiceClient::new(configuration.clone())),
            liveness_service: Box::new(liveness_service::LivenessServiceClient::new(configuration.clone())),
            location_service: Box::new(location_service::LocationServiceClient::new(configuration.clone())),
            moonbreeze_service: Box::new(moonbreeze_service::MoonbreezeServiceClient::new(configuration.clone())),
            notification_service: Box::new(notification_service::NotificationServiceClient::new(configuration.clone())),
            otp_service: Box::new(otp_service::OtpServiceClient::new(configuration.clone())),
            postscript_service: Box::new(postscript_service::PostscriptServiceClient::new(configuration.clone())),
            preferences_service: Box::new(preferences_service::PreferencesServiceClient::new(configuration.clone())),
            privacy_setting_service: Box::new(privacy_setting_service::PrivacySettingServiceClient::new(configuration.clone())),
            private_chat_service: Box::new(private_chat_service::PrivateChatServiceClient::new(configuration.clone())),
            realtime_service: Box::new(realtime_service::RealtimeServiceClient::new(configuration.clone())),
            relation_service: Box::new(relation_service::RelationServiceClient::new(configuration.clone())),
            system_configuration_service: Box::new(system_configuration_service::SystemConfigurationServiceClient::new(configuration.clone())),
            tag_service: Box::new(tag_service::TagServiceClient::new(configuration.clone())),
        }
    }
}

impl Api for ApiClient {
    fn account_service(&self) -> &dyn account_service::AccountService {
        self.account_service.as_ref()
    }
    fn article_search_service(&self) -> &dyn article_search_service::ArticleSearchService {
        self.article_search_service.as_ref()
    }
    fn article_service(&self) -> &dyn article_service::ArticleService {
        self.article_service.as_ref()
    }
    fn asset_service(&self) -> &dyn asset_service::AssetService {
        self.asset_service.as_ref()
    }
    fn auth_service(&self) -> &dyn auth_service::AuthService {
        self.auth_service.as_ref()
    }
    fn badge_service(&self) -> &dyn badge_service::BadgeService {
        self.badge_service.as_ref()
    }
    fn comment_service(&self) -> &dyn comment_service::CommentService {
        self.comment_service.as_ref()
    }
    fn domain_service(&self) -> &dyn domain_service::DomainService {
        self.domain_service.as_ref()
    }
    fn emoji_service(&self) -> &dyn emoji_service::EmojiService {
        self.emoji_service.as_ref()
    }
    fn global_chat_service(&self) -> &dyn global_chat_service::GlobalChatService {
        self.global_chat_service.as_ref()
    }
    fn holiday_service(&self) -> &dyn holiday_service::HolidayService {
        self.holiday_service.as_ref()
    }
    fn liveness_service(&self) -> &dyn liveness_service::LivenessService {
        self.liveness_service.as_ref()
    }
    fn location_service(&self) -> &dyn location_service::LocationService {
        self.location_service.as_ref()
    }
    fn moonbreeze_service(&self) -> &dyn moonbreeze_service::MoonbreezeService {
        self.moonbreeze_service.as_ref()
    }
    fn notification_service(&self) -> &dyn notification_service::NotificationService {
        self.notification_service.as_ref()
    }
    fn otp_service(&self) -> &dyn otp_service::OtpService {
        self.otp_service.as_ref()
    }
    fn postscript_service(&self) -> &dyn postscript_service::PostscriptService {
        self.postscript_service.as_ref()
    }
    fn preferences_service(&self) -> &dyn preferences_service::PreferencesService {
        self.preferences_service.as_ref()
    }
    fn privacy_setting_service(&self) -> &dyn privacy_setting_service::PrivacySettingService {
        self.privacy_setting_service.as_ref()
    }
    fn private_chat_service(&self) -> &dyn private_chat_service::PrivateChatService {
        self.private_chat_service.as_ref()
    }
    fn realtime_service(&self) -> &dyn realtime_service::RealtimeService {
        self.realtime_service.as_ref()
    }
    fn relation_service(&self) -> &dyn relation_service::RelationService {
        self.relation_service.as_ref()
    }
    fn system_configuration_service(&self) -> &dyn system_configuration_service::SystemConfigurationService {
        self.system_configuration_service.as_ref()
    }
    fn tag_service(&self) -> &dyn tag_service::TagService {
        self.tag_service.as_ref()
    }
}


