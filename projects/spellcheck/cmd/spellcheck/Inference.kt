package com.alwaldend.spellcheck

import android.content.Context
import android.net.Uri
import android.os.Handler
import android.os.Looper
import android.os.ParcelFileDescriptor
import android.os.SystemClock
import android.system.Os
import com.google.ai.edge.litertlm.Backend
import com.google.ai.edge.litertlm.Contents
import com.google.ai.edge.litertlm.Conversation
import com.google.ai.edge.litertlm.ConversationConfig
import com.google.ai.edge.litertlm.Engine
import com.google.ai.edge.litertlm.EngineConfig
import com.google.ai.edge.litertlm.ExperimentalApi
import com.google.ai.edge.litertlm.ExperimentalFlags
import java.io.File
import java.io.IOException
import java.util.UUID
import java.util.concurrent.Executors
import java.util.concurrent.ScheduledFuture
import java.util.concurrent.TimeUnit

internal data class CheckSettings(val model: String?, val prompt: String)

internal fun Context.checkSettings(): CheckSettings {
  val prefs = getSharedPreferences("models", Context.MODE_PRIVATE)
  return CheckSettings(
      prefs.getString("selected", null), effectivePrompt(prefs.getString("prompt", null)))
}

internal sealed interface CheckResult {
  data class Ready(val text: String, val stats: InferenceStats? = null) : CheckResult

  data class Error(val message: String) : CheckResult

  object Running : CheckResult
}

// Confine the native engine, its cache and all conversations to one worker.
private val checks = Executors.newSingleThreadScheduledExecutor()
private val main = Handler(Looper.getMainLooper())

private object ModelEngine {
  private var current: LoadedEngine<Engine>? = null
  private var currentFile: File? = null
  private var expiry: ScheduledFuture<*>? = null

  private fun close() {
    current?.engine?.close()
    current = null
    currentFile = null
  }

  fun releaseWhenIdle() {
    expiry?.cancel(false)
    expiry = checks.schedule({ close() }, 60, TimeUnit.SECONDS)
  }

  fun clear(context: Context) {
    val directory = File(context.cacheDir, "proofreading")
    checks.execute {
      close()
      directory.deleteRecursively()
    }
  }

  @OptIn(ExperimentalApi::class)
  fun load(context: Context, model: String): LoadedEngine<Engine> {
    val directory = File(context.cacheDir, "proofreading")
    val descriptor =
        context.contentResolver.openFileDescriptor(Uri.parse(model), "r") ?: throw IOException()
    val file =
        ParcelFileDescriptor.AutoCloseInputStream(descriptor).use { input ->
          val stat = Os.fstat(descriptor.fileDescriptor)
          val identity = "$model|${stat.st_size}|${stat.st_mtime}|${stat.st_ino}"
          val key = UUID.nameUUIDFromBytes(identity.toByteArray())
          val target = File(directory, "$key.litertlm")
          val signature = ByteArray(8)
          if (input.read(signature) != signature.size ||
              !signature.contentEquals("LITERTLM".toByteArray())) {
            throw IOException()
          }
          if (currentFile == target && target.exists()) return checkNotNull(current)
          close()
          // LiteRT-LM needs a filesystem path. A document grant only permits reads via its
          // descriptor.
          if (!target.exists() || target.length() != stat.st_size) {
            directory.deleteRecursively()
            directory.mkdirs()
            if (directory.usableSpace < stat.st_size) throw NoModelSpace()
            val temp = File(directory, "import.tmp")
            try {
              temp.outputStream().use { out ->
                out.write(signature)
                input.copyTo(out, 1024 * 1024)
              }
              if (temp.length() != stat.st_size || !temp.renameTo(target)) throw IOException()
            } finally {
              temp.delete()
            }
          }
          target
        }
    ExperimentalFlags.enableBenchmark = true
    val engine = initializeEngine { backend ->
      val config =
          EngineConfig(
              modelPath = file.path,
              backend =
                  when (backend) {
                    InferenceBackend.GPU -> Backend.GPU()
                    InferenceBackend.CPU -> Backend.CPU()
                  },
              maxNumTokens = 4096,
              cacheDir = directory.path)
      Engine(config).apply { initialize() }
    }
    currentFile = file
    current = engine
    return engine
  }
}

private class NoModelSpace : IOException()

internal fun Context.clearModelCache() = ModelEngine.clear(this)

@OptIn(ExperimentalApi::class)
private fun Conversation.stats(backend: InferenceBackend, elapsedMs: Long): InferenceStats {
  // A runtime without counters must still return its correction.
  val info =
      try {
        getBenchmarkInfo()
      } catch (_: Exception) {
        null
      }
  return InferenceStats(
      backend, elapsedMs, info?.lastDecodeTokenCount ?: 0, info?.lastDecodeTokensPerSecond ?: 0.0)
}

internal class LocalCheck {
  @Volatile private var canceled = false
  private var conversation: Conversation? = null

  @Synchronized
  fun cancel() {
    canceled = true
    conversation?.cancelProcess()
  }

  fun start(
      context: Context,
      settings: CheckSettings,
      text: String,
      deliver: (CheckResult) -> Unit
  ) {
    val app = context.applicationContext
    val model = settings.model
    if (model == null || text.isBlank()) {
      deliver(CheckResult.Ready(text))
      return
    }
    checks.execute {
      if (canceled) return@execute
      val result =
          try {
            val (engine, backend) = ModelEngine.load(app, model)
            if (canceled) return@execute
            val request = ConversationConfig(systemInstruction = Contents.of(settings.prompt))
            engine.createConversation(request).use { chat ->
              synchronized(this) {
                if (canceled) return@execute
                conversation = chat
              }
              try {
                val start = SystemClock.elapsedRealtime()
                val reply = chat.sendMessage(text)
                val elapsed = SystemClock.elapsedRealtime() - start
                CheckResult.Ready(
                    correctedText(text, reply.contents.toString()), chat.stats(backend, elapsed))
              } finally {
                synchronized(this) { conversation = null }
              }
            }
          } catch (_: NoModelSpace) {
            CheckResult.Error("Free up storage for a private copy of the selected model.")
          } catch (_: IOException) {
            CheckResult.Error("Choose a local .litertlm model file in Settings.")
          } catch (_: SecurityException) {
            CheckResult.Error("Model access was lost. Add the file again in Settings.")
          } catch (_: LinkageError) {
            CheckResult.Error("LiteRT-LM is unavailable on this device.")
          } catch (_: Exception) {
            CheckResult.Error("Couldn’t check this text. Try a shorter draft or another model.")
          } finally {
            ModelEngine.releaseWhenIdle()
          }
      main.post { if (!canceled) deliver(result) }
    }
  }
}
