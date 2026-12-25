package io.github.kevsosmooth.tvremote

import android.content.Context
import android.net.LocalServerSocket
import android.net.VpnService
import android.os.Build
import android.os.ParcelFileDescriptor
import android.os.Process
import android.system.ErrnoException
import android.system.Os
import android.system.OsConstants
import android.system.StructPollfd
import android.util.Log
import java.io.IOException

/**
 * Fire OS refuses adb connections that start on the TV itself. This opens a
 * private VPN interface holding only two addresses, so tvlink can reach adb as if
 * from another device. No other traffic on the TV goes through it.
 */
class AdbTunnel private constructor(
    private val server: LocalServerSocket,
    private val tun: ParcelFileDescriptor,
    /** The tvlink options that use this interface. */
    val options: List<String>,
) {
    /**
     * Lets go of the interface. tvlink has its own copy once it took it, so the VPN
     * ends when both are closed. Safe to call twice.
     */
    @Synchronized
    fun close() {
        // Not use(): LocalServerSocket is only Closeable from Android 9.
        server.close()
        tun.close()
    }

    /**
     * Gives the interface to tvlink, the only program running as this app. Gives up
     * if tvlink never asks, so the VPN does not stay on with nothing using it.
     */
    private fun handOver() {
        try {
            while (waitForClient()) {
                server.accept().use { client ->
                    if (client.peerCredentials.uid == Process.myUid()) {
                        client.setFileDescriptorsForSend(arrayOf(tun.fileDescriptor))
                        client.outputStream.write(1)
                        return
                    }
                }
            }
        } catch (e: IOException) {
            Log.w("AdbTunnel", "tvlink did not take the tunnel", e)
        } catch (e: ErrnoException) {
            Log.w("AdbTunnel", "tvlink did not take the tunnel", e)
        } finally {
            close()
        }
    }

    private fun waitForClient(): Boolean {
        val poll = StructPollfd().apply {
            fd = server.fileDescriptor
            events = OsConstants.POLLIN.toShort()
        }
        return Os.poll(arrayOf(poll), HANDOVER_TIMEOUT_MS) > 0
    }

    companion object {
        private const val TV_ADDRESS = "10.243.87.1"
        private const val HELPER_ADDRESS = "10.243.87.2"
        private const val NETWORK = "10.243.87.0"
        private const val PREFIX = 30
        private const val MTU = 1500
        private const val HANDOVER_TIMEOUT_MS = 15_000

        fun needed(context: Context) = context.packageManager.hasSystemFeature("amazon.hardware.fire_tv")

        /** Opens the interface and waits in the background for tvlink to take it. */
        fun open(service: VpnService): AdbTunnel {
            val tun = service.Builder()
                .setSession(service.getString(R.string.app_name))
                .setMtu(MTU)
                .addAddress(TV_ADDRESS, PREFIX)
                .addRoute(NETWORK, PREFIX)
                // Without this Android would cut off IPv6 for the whole TV.
                .allowFamily(OsConstants.AF_INET6)
                // Other apps keep choosing their own network, and see it as unmetered as before.
                .allowBypass()
                .apply { if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) setMetered(false) }
                .establish() ?: throw IOException(service.getString(R.string.vpn_needed))
            val name = "${service.packageName}.tun.${System.nanoTime()}"
            val server = try {
                LocalServerSocket(name)
            } catch (e: IOException) {
                tun.close()
                throw e
            }
            val options = listOf("--target", "$TV_ADDRESS:5555", "--tun-addr", HELPER_ADDRESS, "--tun-socket", "@$name")
            return AdbTunnel(server, tun, options).also { Thread(it::handOver, "tun-handover").start() }
        }
    }
}
