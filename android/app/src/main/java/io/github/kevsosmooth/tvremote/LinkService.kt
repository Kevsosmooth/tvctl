package io.github.kevsosmooth.tvremote

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.net.VpnService
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.util.Log
import java.io.File
import java.io.IOException

/**
 * Runs tvlink (bundled as libtvlink.so) while the TV owner keeps remote help on.
 * tvlink forwards a helper holding the pairing code to the TV's own adb.
 */
class LinkService : VpnService() {
    private val main = Handler(Looper.getMainLooper())

    // Main thread only, like tunnel.
    private var process: Process? = null
    private var tunnel: AdbTunnel? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            ACTION_STOP -> {
                stopLink()
                stopSelf()
            }
            ACTION_NEW_CODE -> {
                stopLink()
                codeFile().delete()
                startLink()
            }
            else -> startLink()
        }
        return START_NOT_STICKY
    }

    override fun onDestroy() {
        stopLink()
        super.onDestroy()
    }

    private fun startLink() {
        if (process != null) return
        goForeground()
        LinkState.update(phase = LinkState.Phase.STARTING, code = null, lastLine = "")
        val binary = File(applicationInfo.nativeLibraryDir, "libtvlink.so")
        val started = try {
            if (AdbTunnel.needed(this)) tunnel = AdbTunnel.open(this)
            val route = tunnel?.options ?: listOf("--target", ADB_TARGET)
            ProcessBuilder(
                listOf(
                    binary.path,
                    "--code-file", codeFile().path,
                    "--android-sdk", Build.VERSION.SDK_INT.toString(),
                ) + route,
            )
                .redirectErrorStream(true)
                .start()
        } catch (e: Exception) {
            closeTunnel()
            LinkState.update(phase = LinkState.Phase.STOPPED, lastLine = "Could not start tvlink: ${e.message}")
            stopSelf()
            return
        }
        process = started
        Thread({ readOutput(started) }, "tvlink-output").start()
    }

    /** Follows tvlink on its own thread; everything it learns is applied on the main one. */
    private fun readOutput(p: Process) {
        try {
            p.inputStream.bufferedReader().forEachLine { line ->
                val phase = LinkState.phaseFor(line)
                val code = if (phase == LinkState.Phase.WAITING) readCode() else null
                whileRunning(p) {
                    LinkState.update(phase = phase ?: LinkState.phase, code = code ?: LinkState.code, lastLine = line)
                }
            }
        } catch (e: IOException) {
            // Expected on Stop: ending tvlink closes its output while this is reading it.
            Log.i("LinkService", "tvlink output closed: ${e.message}")
        }
        val exit = p.waitFor()
        whileRunning(p) {
            process = null
            closeTunnel()
            LinkState.update(phase = LinkState.Phase.STOPPED, code = null, lastLine = "tvlink stopped (exit $exit). ${LinkState.lastLine}")
            stopSelf()
        }
    }

    /** Skips news from a tvlink that was stopped or replaced meanwhile. */
    private fun whileRunning(p: Process, action: () -> Unit) {
        main.post { if (process === p) action() }
    }

    private fun stopLink() {
        closeTunnel()
        val p = process ?: return
        process = null
        p.destroy()
        LinkState.update(phase = LinkState.Phase.STOPPED, code = null, lastLine = "Stopped")
    }

    private fun closeTunnel() {
        tunnel?.close()
        tunnel = null
    }

    private fun readCode(): String? = runCatching { codeFile().readText().trim() }.getOrNull()

    private fun codeFile() = File(filesDir, "tvlink.code")

    private fun goForeground() {
        val nm = getSystemService(NotificationManager::class.java)
        nm.createNotificationChannel(
            NotificationChannel(CHANNEL, getString(R.string.app_name), NotificationManager.IMPORTANCE_LOW),
        )
        val open = PendingIntent.getActivity(
            this, 0, Intent(this, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE,
        )
        val notification = Notification.Builder(this, CHANNEL)
            .setSmallIcon(R.drawable.icon)
            .setContentTitle(getString(R.string.notification_title))
            .setContentIntent(open)
            .setOngoing(true)
            .build()
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            startForeground(NOTIFICATION_ID, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE)
        } else {
            startForeground(NOTIFICATION_ID, notification)
        }
    }

    companion object {
        private const val ADB_TARGET = "127.0.0.1:5555"
        private const val CHANNEL = "link"
        private const val NOTIFICATION_ID = 1
        private const val ACTION_STOP = "stop"
        private const val ACTION_NEW_CODE = "new-code"

        fun start(context: Context) = send(context, null)
        fun stop(context: Context) = send(context, ACTION_STOP)
        fun newCode(context: Context) = send(context, ACTION_NEW_CODE)

        private fun send(context: Context, action: String?) {
            val intent = Intent(context, LinkService::class.java).setAction(action)
            if (action == ACTION_STOP) context.startService(intent) else context.startForegroundService(intent)
        }
    }
}
