package com.alwaldend.src.projects.inference_android.tensor_jit

import android.content.Context
import android.net.Uri
import android.os.SystemClock
import com.google.ai.edge.litert.Accelerator
import com.google.ai.edge.litert.CompiledModel
import com.google.ai.edge.litert.Environment
import com.google.ai.edge.litert.TensorBuffer
import java.io.File
import java.io.IOException
import java.nio.ByteBuffer

/** Runs the Tensor experiment synchronously on the caller’s worker thread. */
class TensorProbe(private val report: (String) -> Unit) {
  companion object {
    fun temporaryModel(context: Context) = File(context.cacheDir, "tensor-probe.tflite")
  }

  private fun decode(graph: CompiledModel, file: File) {
    val (inputNames, outputNames) = Graph.decodeNames(file)
    val inputs = linkedMapOf<String, TensorBuffer>()
    val outputs = linkedMapOf<String, TensorBuffer>()
    try {
      val sizes =
          inputNames.associateWith { name ->
            val bytes = graph.getInputBufferRequirements(name, "decode").bufferSize
            if (bytes !in 1..(128 shl 20)) throw IOException("Unsupported input size")
            bytes
          }
      val zeros = ByteBuffer.allocateDirect(sizes.values.maxOrNull() ?: 0)
      for ((name, size) in sizes) {
        val input = graph.createInputBuffer(name, "decode")
        inputs[name] = input
        zeros.clear()
        zeros.limit(size)
        input.write(zeros)
      }
      for (name in outputNames) outputs[name] = graph.createOutputBuffer(name, "decode")
      val before = SystemClock.elapsedRealtime()
      graph.run(inputs, outputs, "decode")
      report("One zero-input decode completed in ${SystemClock.elapsedRealtime() - before} ms.")
    } finally {
      inputs.values.forEach { it.close() }
      outputs.values.forEach { it.close() }
    }
  }

  fun run(context: Context, uri: Uri) {
    var stage = "Copy"
    val model = temporaryModel(context)
    try {
      val source =
          context.contentResolver.openInputStream(uri) ?: throw IOException("Cannot open document")
      source.use { input -> model.outputStream().use { Graph.extract(input, it) } }
      stage = "Tensor runtime setup"
      val dir = context.applicationInfo.nativeLibraryDir
      val paths =
          mapOf(
              Environment.Option.CompilerPluginLibraryDir to dir,
              Environment.Option.DispatchLibraryDir to dir)
      Environment.create(paths).use { env ->
        val accelerators = env.getAvailableAccelerators()
        report("Available accelerators: $accelerators")
        if (Accelerator.NPU !in accelerators) {
          report("NPU unavailable")
          return
        }
        stage = "NPU compilation"
        report("Compiling ${model.length() / 1048576} MiB on device…")
        val start = SystemClock.elapsedRealtime()
        CompiledModel.create(model.path, CompiledModel.Options(Accelerator.NPU), env).use { graph ->
          report("Model prepared in ${SystemClock.elapsedRealtime() - start} ms")
          if (!graph.isNonCpuFullyAccelerated()) {
            report("Full NPU acceleration was not confirmed. Skipping decode.")
            return
          }
          report("Runtime reports full non-CPU acceleration.")
          stage = "Zero-input decode"
          decode(graph, model)
          report("Check native logs for compiler activity. This test does not generate text.")
        }
      }
    } catch (failure: Exception) {
      report("$stage failed\n$failure")
    } catch (failure: LinkageError) {
      report("$stage failed\n$failure")
    } finally {
      if (model.exists() && !model.delete())
          report("Clear the app cache to remove the temporary copy.")
    }
  }
}
