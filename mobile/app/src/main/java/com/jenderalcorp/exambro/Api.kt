package com.jenderalcorp.exambro

import java.io.IOException
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerializationException
import kotlinx.serialization.json.Json
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody

@Serializable
data class LoginRequest(
    @SerialName("proctor_email") val proctorEmail: String,
    val token: String,
    val name: String,
    @SerialName("device_id") val deviceId: String,
    @SerialName("device_name") val deviceName: String,
    @SerialName("app_version") val appVersion: String,
    val platform: String,
)

@Serializable
data class Session(
    @SerialName("session_token") val token: String,
    @SerialName("exam_url") val examUrl: String,
    @SerialName("allowed_hosts") val allowedHosts: List<String>,
    @SerialName("room_name") val roomName: String,
    @SerialName("participant_name") val participantName: String,
    @SerialName("violation_count") val violationCount: Int,
    @SerialName("sync_interval_seconds") val syncIntervalSeconds: Long,
)

@Serializable
data class EventBody(val id: String, val type: String, val detail: String, @SerialName("age_ms") val ageMs: Long)

@Serializable
data class SyncRequest(val locked: Boolean, val events: List<EventBody>)

@Serializable
data class SyncResponse(
    val finished: Boolean,
    @SerialName("room_name") val roomName: String,
    @SerialName("violation_count") val violationCount: Int,
)

@Serializable
private data class ErrorBody(val error: Detail) {
    @Serializable
    data class Detail(val code: String, val message: String)
}

/** [message] sudah siap ditampilkan ke siswa. */
class ApiException(val code: String, message: String) : Exception(message)

fun parseServer(raw: String): HttpUrl? {
    val text = raw.trim().trimEnd('/')
    return (if ("://" in text) text else "https://$text").toHttpUrlOrNull()
}

class Api(private val base: HttpUrl) {
    private val http = OkHttpClient.Builder().callTimeout(10, TimeUnit.SECONDS).build()
    private val json = Json { ignoreUnknownKeys = true }

    suspend fun login(body: LoginRequest): Session =
        json.decode(post("api/client/login", null, json.encodeToString(body)))

    suspend fun sync(token: String, body: SyncRequest, finish: Boolean): SyncResponse =
        json.decode(post(if (finish) "api/client/finish" else "api/client/sync", token, json.encodeToString(body)))

    private inline fun <reified T> Json.decode(text: String): T = try {
        decodeFromString<T>(text)
    } catch (_: SerializationException) {
        throw ApiException("bad_response", "Jawaban server tidak dikenali. Periksa alamat server.")
    }

    private suspend fun post(path: String, token: String?, body: String): String = withContext(Dispatchers.IO) {
        val request = Request.Builder()
            .url(base.newBuilder().addPathSegments(path).build())
            .post(body.toRequestBody("application/json".toMediaType()))
            .apply { if (token != null) header("Authorization", "Bearer $token") }
            .build()
        val (status, text) = try {
            http.newCall(request).execute().use { it.code to it.body.string() }
        } catch (_: IOException) {
            throw ApiException("network", "Server tidak dapat dihubungi. Periksa koneksi internet.")
        }
        if (status in 200..299) return@withContext text
        val error = runCatching { json.decodeFromString<ErrorBody>(text).error }.getOrNull()
        throw ApiException(error?.code ?: "http_$status", error?.message ?: "Server menjawab dengan status $status")
    }
}
