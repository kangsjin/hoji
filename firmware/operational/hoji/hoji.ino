#include <WiFi.h>
#include "secrets.h"
#include <WiFiClientSecure.h>
#include <HTTPClient.h>
#include "certs.h"

const char* API_URL = "https://api.nijoos.com/jobs/next";

unsigned long lastPoll = 0;
unsigned long lastWiFiRetry = 0;

const unsigned long POLL_INTERVAL = 30000;
const unsigned long WIFI_RETRY_INTERVAL = 5000;

void pollJob() {
  if (WiFi.status() != WL_CONNECTED) {
    Serial.println("Wi-Fi unavailable - skip HTTPS request");
    return;
  }

  WiFiClientSecure client;
  client.setCACert(ROOT_CA_CERTIFICATE);

  HTTPClient http;

  if (!http.begin(client, API_URL)) {
    Serial.println("HTTPS setup failed");
    return;
  }

  int statusCode = http.GET();

  Serial.print("HTTP status: ");
  Serial.println(statusCode);

  if (statusCode == HTTP_CODE_OK) {
    Serial.println("Job response:");
    Serial.println(http.getString());
  } else if (statusCode == HTTP_CODE_NO_CONTENT) {
    Serial.println("No queued job");
  }

  http.end();
}


void setup() {
  Serial.begin(115200);

  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);

  while (WiFi.status() != WL_CONNECTED) {
    delay(500);
    Serial.print(".");
  }

  Serial.println();
  Serial.println("Wi-Fi connected");
  Serial.println(WiFi.localIP());

  pollJob();
}

void loop() {
   unsigned long now = millis();

  if (WiFi.status() != WL_CONNECTED) {
    if (now - lastWiFiRetry >= WIFI_RETRY_INTERVAL) {
      lastWiFiRetry = now;

      Serial.println("Wi-Fi disconnected - reconnecting...");
      WiFi.reconnect();
    }

    return;
  }

  if (now - lastPoll >= POLL_INTERVAL) {
    lastPoll = now;
    pollJob();
  }
}
