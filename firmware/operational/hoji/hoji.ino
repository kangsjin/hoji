#include <WiFi.h>
#include "secrets.h"
#include <WiFiClientSecure.h>
#include <HTTPClient.h>
#include "certs.h"
#include <ArduinoJson.h>

const char* API_BASE_URL = "https://api.nijoos.com/jobs";

unsigned long lastPoll = 0;
bool wifiConnecting = false;
unsigned long wifiConnectStartedAt = 0;
const unsigned long WIFI_CONNECT_TIMEOUT = 15000;
const unsigned long POLL_INTERVAL = 30000;

void printSafeText(const char* text) {
  if (text == nullptr) {
    return;
  }

  for (size_t i = 0; text[i] != '\0'; i++) {
    uint8_t c = static_cast<uint8_t>(text[i]);

    if (c >= 0x20 && c <= 0x7E) {
      Serial2.write(c);
    }
  }

  Serial2.write('\n');
}

void printDocument(JsonArray lines) {
  for (JsonObject line : lines) {
    const char* text = line["text"] | "";
    const char* fontSize = line["fontSize"] | "normal";
    const char* align = line["align"] | "left";
    bool bold = line["bold"] | false;

    uint8_t alignment = 0;

    if (strcmp(align, "center") == 0) {
      alignment = 1;
    } else if (strcmp(align, "right") == 0) {
      alignment = 2;
    }

    uint8_t size = 0x00;

    if (strcmp(fontSize, "large") == 0) {
      size = 0x11;
    }

    Serial2.write(0x1B);
    Serial2.write(0x61);
    Serial2.write(alignment);

    Serial2.write(0x1B);
    Serial2.write(0x45);
    Serial2.write(bold ? 1 : 0);

    Serial2.write(0x1D);
    Serial2.write(0x21);
    Serial2.write(size);

    printSafeText(text);
  }

  Serial2.write(0x1B);
  Serial2.write(0x45);
  Serial2.write(0);

  Serial2.write(0x1D);
  Serial2.write(0x21);
  Serial2.write(0);

  Serial2.write('\n');
  Serial2.write('\n');
  Serial2.write('\n');

  Serial2.flush();
}

bool acknowledgeJob(int jobId) {
  if (WiFi.status() != WL_CONNECTED) {
    Serial.println("Wi-Fi unavailable - skip ACK");
    return false;
  }

  WiFiClientSecure client;
  client.setCACert(ROOT_CA_CERTIFICATE);
  client.setTimeout(15000);

  HTTPClient http;

  String ackURL =
    String(API_BASE_URL) + "/" + String(jobId) + "/ack";

  if (!http.begin(client, ackURL)) {
    Serial.println("ACK HTTPS setup failed");
    return false;
  }

  http.addHeader("X-Device-Token", DEVICE_TOKEN);

  int statusCode = http.POST("");

  Serial.print("ACK status: ");
  Serial.println(statusCode);

  http.end();

  return statusCode == HTTP_CODE_OK;
}

void pollJob() {
  if (WiFi.status() != WL_CONNECTED) {
    Serial.println("Wi-Fi unavailable - skip HTTPS request");
    return;
  }

  Serial.print("Wi-Fi status: ");
  Serial.println(WiFi.status());

  Serial.print("RSSI: ");
  Serial.println(WiFi.RSSI());

  Serial.print("Free heap: ");
  Serial.println(ESP.getFreeHeap());

  WiFiClientSecure client;
  client.setCACert(ROOT_CA_CERTIFICATE);
  client.setTimeout(15000);

  HTTPClient http;

  String nextURL = String(API_BASE_URL) + "/next";

  if (!http.begin(client, nextURL)) {
    Serial.println("HTTPS setup failed");
    return;
  }

  http.addHeader("X-Device-Token", DEVICE_TOKEN);

  int statusCode = http.GET();

  Serial.print("HTTP status: ");
  Serial.print(statusCode);
  Serial.print(" (");
  Serial.print(http.errorToString(statusCode));
  Serial.println(")");

  if (statusCode == HTTP_CODE_OK) {
    String payload = http.getString();

    JsonDocument doc;
    DeserializationError error = deserializeJson(doc, payload);

    if (error) {
      Serial.print("JSON parse failed: ");
      Serial.println(error.c_str());
      http.end();
      return;
    }

    int jobId = doc["id"] | -1;
    JsonObject document = doc["document"].as<JsonObject>();
    int version = document["version"] | 0;
    JsonArray lines = document["lines"].as<JsonArray>();

    if (jobId < 0 || version == 0 || lines.isNull()) {
      Serial.println("Invalid job document");
      http.end();
      return;
    }

    printDocument(lines);
    Serial.println("Job printed");

    http.end();

    if (acknowledgeJob(jobId)) {
      Serial.println("Job acknowledged");
    } else {
      Serial.println("Job ACK failed");
    }

    return;
  } else if (statusCode == HTTP_CODE_NO_CONTENT) {
    Serial.println("No queued job");
  }

  http.end();
}

void setup() {
  Serial.begin(115200);

  Serial2.begin(9600, SERIAL_8N1, -1, 17);
  delay(2000);

  const uint8_t reset[] = { 0x1B, 0x40 };
  Serial2.write(reset, sizeof(reset));
  Serial2.flush();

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
    if (!wifiConnecting) {
      Serial.println("Wi-Fi disconnected - starting connection...");

      WiFi.disconnect(false, false);
      delay(100);
      WiFi.begin(WIFI_SSID, WIFI_PASSWORD);

      wifiConnecting = true;
      wifiConnectStartedAt = now;
    }

    if (now - wifiConnectStartedAt >= WIFI_CONNECT_TIMEOUT) {
      Serial.println("Wi-Fi connection timeout - restarting ESP32");

      delay(100);
      ESP.restart();
    }

    return;
  }

  wifiConnecting = false;

  if (now - lastPoll >= POLL_INTERVAL) {
    lastPoll = now;
    pollJob();
  }
}
