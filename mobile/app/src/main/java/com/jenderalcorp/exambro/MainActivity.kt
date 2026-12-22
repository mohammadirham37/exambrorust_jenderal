package com.jenderalcorp.exambro

import android.app.ActivityManager
import android.content.pm.PackageManager
import android.graphics.Color
import android.os.Build
import android.os.Bundle
import android.os.PowerManager
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.activity.viewModels
import androidx.compose.runtime.LaunchedEffect
import androidx.lifecycle.lifecycleScope
import java.net.InetAddress
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

class MainActivity : ComponentActivity() {
    private val vm: ExamViewModel by viewModels()

    /** Pemilih berkas membuka activity lain; itu bukan pelanggaran. */
    var pickingFile = false
    private var wasPinned = false

    private val isPinned
        get() = getSystemService(ActivityManager::class.java).lockTaskModeState != ActivityManager.LOCK_TASK_MODE_NONE

    private var permissionAnswer: CompletableDeferred<Boolean>? = null
    private val permissionRequest = registerForActivityResult(ActivityResultContracts.RequestPermission()) {
        permissionAnswer?.complete(it)
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge(SystemBarStyle.dark(Color.TRANSPARENT), SystemBarStyle.dark(Color.TRANSPARENT))
        setContent {
            val active = vm.exam != null
            LaunchedEffect(active) {
                if (active) guardExam() else releaseDevice()
            }
            ExamBroTheme {
                val exam = vm.exam
                if (exam == null) LoginScreen(vm, onLogin = ::login)
                else ExamScreen(exam, onPin = ::pin, onFinish = vm::finish, onBlocked = { vm.report("navigation_blocked", it) })
            }
        }
    }

    private fun login(email: String, token: String, name: String) {
        lifecycleScope.launch {
            allowLocalNetwork(BuildConfig.SERVER)
            vm.login(email, token, name)
        }
    }

    /** Android 17+ memblokir server di jaringan lokal sampai pengguna mengizinkan. */
    private suspend fun allowLocalNetwork(address: String) {
        if (Build.VERSION.SDK_INT < 37 || checkSelfPermission(LOCAL_NETWORK) == PackageManager.PERMISSION_GRANTED) return
        val host = address.toHttpUrlOrNull()?.host ?: return
        val local = withContext(Dispatchers.IO) {
            runCatching { InetAddress.getAllByName(host).any { it.isSiteLocalAddress || it.isLinkLocalAddress } }
                .getOrDefault(false)
        }
        if (!local) return
        permissionAnswer = CompletableDeferred()
        permissionRequest.launch(LOCAL_NETWORK)
        permissionAnswer?.await()
    }

    /** Menampilkan dialog sistem "Sematkan aplikasi?". */
    private fun pin() {
        if (!isPinned) startLockTask()
    }

    private suspend fun guardExam() {
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE or WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) window.setHideOverlayWindows(true)
        wasPinned = false
        vm.exam?.let { allowLocalNetwork(it.session.examUrl) }
        pin()
        while (true) {
            val pinned = isPinned
            if (wasPinned && !pinned) vm.report("screen_unpinned")
            wasPinned = pinned
            if (isInMultiWindowMode) vm.report("split_screen")
            vm.setLocked(pinned && !isInMultiWindowMode)
            delay(500)
        }
    }

    private fun releaseDevice() {
        if (isPinned) stopLockTask()
        window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE or WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) window.setHideOverlayWindows(false)
    }

    override fun onStop() {
        super.onStop()
        // Layar mati karena tombol daya bukan perpindahan aplikasi.
        if (!pickingFile && getSystemService(PowerManager::class.java).isInteractive) vm.report("app_left")
    }

    private companion object {
        const val LOCAL_NETWORK = "android.permission.ACCESS_LOCAL_NETWORK"
    }
}
