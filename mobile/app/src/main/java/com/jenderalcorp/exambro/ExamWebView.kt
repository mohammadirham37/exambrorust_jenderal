package com.jenderalcorp.exambro

import android.annotation.SuppressLint
import android.content.Context
import android.net.Uri
import android.view.ActionMode
import android.view.View
import android.webkit.CookieManager
import android.webkit.RenderProcessGoneDetail
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebResourceRequest
import android.webkit.WebStorage
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.activity.compose.BackHandler
import androidx.activity.compose.LocalActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.viewinterop.AndroidView
import androidx.webkit.WebViewCompat
import androidx.webkit.WebViewFeature

private const val GUARD_JS = """
for (const t of ['copy','cut','paste','contextmenu','dragstart','drop'])
  window.addEventListener(t, e => { e.preventDefault(); e.stopImmediatePropagation(); }, true);
"""

/** WebView tanpa menu salin/tempel saat teks ditekan lama. */
private class LockedWebView(context: Context) : WebView(context) {
    override fun startActionMode(callback: ActionMode.Callback?): ActionMode? = null
    override fun startActionMode(callback: ActionMode.Callback?, type: Int): ActionMode? = null
}

@SuppressLint("SetJavaScriptEnabled")
@Composable
fun ExamWebView(session: Session, reload: Int, visible: Boolean, onBlocked: (String) -> Unit) {
    val activity = LocalActivity.current as MainActivity
    var view by remember { mutableStateOf<WebView?>(null) }
    var crashes by remember { mutableIntStateOf(0) }
    var pendingFile by remember { mutableStateOf<ValueCallback<Array<Uri>>?>(null) }
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        activity.pickingFile = false
        pendingFile?.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(result.resultCode, result.data))
        pendingFile = null
    }

    fun allowed(url: String): Boolean {
        val ok = navigationAllowed(url, session.allowedHosts)
        if (!ok) onBlocked(Uri.parse(url).host ?: url.substringBefore(':'))
        return ok
    }

    // Tombol kembali tidak pernah keluar dari ujian.
    BackHandler { view?.takeIf { it.canGoBack() }?.goBack() }
    LaunchedEffect(reload) {
        if (reload > 0) view?.apply { if (url == null) loadUrl(session.examUrl) else reload() }
    }

    key(crashes) {
        AndroidView(
            modifier = Modifier.fillMaxSize(),
            update = { it.visibility = if (visible) View.VISIBLE else View.INVISIBLE },
            onRelease = {
                it.destroy()
                // HP bisa dipakai bergantian; jangan simpan login siswa.
                CookieManager.getInstance().removeAllCookies(null)
                WebStorage.getInstance().deleteAllData()
            },
            factory = { context ->
                LockedWebView(context).apply {
                    view = this
                    filterTouchesWhenObscured = true
                    settings.javaScriptEnabled = true
                    settings.domStorageEnabled = true
                    settings.useWideViewPort = true
                    settings.loadWithOverviewMode = true
                    settings.builtInZoomControls = true
                    settings.displayZoomControls = false
                    settings.allowFileAccess = false
                    settings.allowContentAccess = false
                    CookieManager.getInstance().setAcceptThirdPartyCookies(this, true)
                    if (WebViewFeature.isFeatureSupported(WebViewFeature.DOCUMENT_START_SCRIPT)) {
                        WebViewCompat.addDocumentStartJavaScript(this, GUARD_JS, setOf("*"))
                    }
                    webViewClient = object : WebViewClient() {
                        override fun shouldOverrideUrlLoading(v: WebView, request: WebResourceRequest) =
                            request.isForMainFrame && !allowed(request.url.toString())

                        // Pengalihan lewat POST tidak melewati fungsi di atas.
                        override fun onPageStarted(v: WebView, url: String, favicon: android.graphics.Bitmap?) {
                            if (!allowed(url)) {
                                v.stopLoading()
                                v.loadUrl(session.examUrl)
                            }
                        }

                        override fun onRenderProcessGone(v: WebView, detail: RenderProcessGoneDetail): Boolean {
                            crashes++ // buat WebView baru, jangan ikut menutup aplikasi
                            return true
                        }
                    }
                    webChromeClient = object : WebChromeClient() {
                        override fun onShowFileChooser(
                            v: WebView, callback: ValueCallback<Array<Uri>>, params: FileChooserParams,
                        ): Boolean {
                            pendingFile?.onReceiveValue(null)
                            pendingFile = callback
                            activity.pickingFile = true
                            return runCatching { picker.launch(params.createIntent()) }.onFailure {
                                activity.pickingFile = false
                                pendingFile = null
                            }.isSuccess
                        }
                    }
                    loadUrl(session.examUrl)
                }
            },
        )
    }
}
