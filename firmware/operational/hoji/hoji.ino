#include <WiFi.h>
#include "secrets.h"
#include <WiFiClientSecure.h>
#include <HTTPClient.h>
#include "certs.h"

const char* API_URL = "https://api.nijoos.com/health";

void checkHealth() {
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

  if (statusCode > 0) {
    Serial.println(http.getString());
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

  checkHealth();
}

void loop() {
}
