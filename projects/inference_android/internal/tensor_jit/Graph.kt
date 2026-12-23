package com.alwaldend.src.projects.inference_android.tensor_jit

import java.io.DataInputStream
import java.io.File
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.nio.BufferUnderflowException
import java.nio.ByteBuffer
import java.nio.ByteOrder
import java.nio.channels.FileChannel

/** Streams a standalone TFLite graph or the single TFLiteModel in a LiteRT-LM v1 file. */
internal object Graph {
  private fun ByteBuffer.ref(pos: Int) = Math.addExact(pos, getInt(pos))

  private fun ByteBuffer.field(table: Int, index: Int): Int {
    val vt = Math.subtractExact(table, getInt(table))
    val offset = 4 + 2 * index
    if (getShort(vt).toUShort().toInt() <= offset) throw IOException("Missing model field")
    val delta = getShort(vt + offset).toUShort().toInt()
    if (delta == 0) throw IOException("Empty model field")
    return Math.addExact(table, delta)
  }

  // TFLite Model.signature_defs -> SignatureDef -> TensorMap names.
  private fun ByteBuffer.name(table: Int, index: Int): String {
    val pos = ref(field(table, index))
    val length = getInt(pos)
    if (length !in 1..1024) throw IOException("Invalid signature name")
    val data = ByteArray(length)
    position(pos + 4)
    get(data)
    return data.decodeToString()
  }

  private fun ByteBuffer.tables(table: Int, index: Int): IntArray {
    val pos = ref(field(table, index))
    val count = getInt(pos)
    if (count !in 1..4096) throw IOException("Invalid signature size")
    return IntArray(count) { ref(pos + 4 + 4 * it) }
  }

  fun decodeNames(model: File): Pair<Array<String>, Array<String>> {
    try {
      return model.inputStream().channel.use { channel ->
        // Vtables can follow the weights. Map lazily up to the JVM buffer limit.
        val size = minOf(channel.size(), Int.MAX_VALUE.toLong())
        val b = channel.map(FileChannel.MapMode.READ_ONLY, 0, size).order(ByteOrder.LITTLE_ENDIAN)
        val signature =
            b.tables(b.ref(0), 7).firstOrNull { b.name(it, 2) == "decode" }
                ?: throw IOException("No decode signature")
        fun names(side: Int) = b.tables(signature, side).map { b.name(it, 0) }.toTypedArray()
        names(0) to names(1)
      }
    } catch (e: RuntimeException) {
      when (e) {
        is IndexOutOfBoundsException,
        is ArithmeticException,
        is IllegalArgumentException,
        is BufferUnderflowException -> throw IOException("Unsupported TFLite signature metadata", e)
        else -> throw e
      }
    }
  }

  // Field indices follow schema/core/litertlm_header_schema.fbs in LiteRT-LM.
  private fun ByteBuffer.section(): Pair<Long, Long> {
    try {
      val sections = ref(field(ref(0), 1))
      val vector = ref(field(sections, 0))
      val count = getInt(vector)
      if (count !in 1..limit() / 4) throw IOException("Invalid section count")
      var graph: Pair<Long, Long>? = null
      repeat(count) {
        val entry = ref(vector + 4 + 4 * it)
        when (get(field(entry, 3)).toInt()) {
          7 -> throw IOException("External weights are unsupported")
          3 -> {
            if (graph != null) throw IOException("Choose a single-graph bundle")
            graph = getLong(field(entry, 1)) to getLong(field(entry, 2))
          }
        }
      }
      return graph ?: throw IOException("No TFLite model")
    } catch (e: IndexOutOfBoundsException) {
      throw IOException("Malformed LiteRT-LM header", e)
    } catch (e: ArithmeticException) {
      throw IOException("Malformed LiteRT-LM header", e)
    }
  }

  fun extract(source: InputStream, out: OutputStream) {
    val input = DataInputStream(source)
    val prefix = ByteArray(32)
    input.readFully(prefix, 0, 8)
    var remaining = -1L
    if (String(prefix, 0, 8, Charsets.US_ASCII) == "LITERTLM") {
      input.readFully(prefix, 8, 24)
      val fixed = ByteBuffer.wrap(prefix).order(ByteOrder.LITTLE_ENDIAN)
      val end = fixed.getLong(24)
      if (fixed.getInt(8) != 1 || end !in 33L..16384L)
          throw IOException("Unsupported LiteRT-LM header")
      val header = ByteArray(end.toInt() - 32)
      input.readFully(header)
      val (start, stop) = ByteBuffer.wrap(header).order(ByteOrder.LITTLE_ENDIAN).section()
      if (start < end || stop <= start || stop - start < 8) throw IOException("Invalid graph range")
      var gap = start - end
      while (gap > 0) {
        val skipped = input.skip(gap)
        if (skipped == 0L) {
          input.readByte()
          gap--
        } else gap -= skipped
      }
      remaining = stop - start - 8
      input.readFully(prefix, 0, 8)
    }
    if (String(prefix, 4, 4, Charsets.US_ASCII) != "TFL3")
        throw IOException("Expected a LiteRT-LM bundle or TFLite graph")
    out.write(prefix, 0, 8)
    if (remaining < 0) {
      input.copyTo(out, 1024 * 1024)
      return
    }
    val chunk = ByteArray(1024 * 1024)
    while (remaining > 0) {
      val n = input.read(chunk, 0, minOf(remaining, chunk.size.toLong()).toInt())
      if (n < 0) throw IOException("Truncated model")
      out.write(chunk, 0, n)
      remaining -= n
    }
  }
}
