package com.alwaldend.src.projects.inference_android.tensor_jit

import java.io.ByteArrayOutputStream
import java.io.File
import java.io.IOException
import java.io.RandomAccessFile
import java.nio.ByteBuffer
import java.nio.ByteOrder
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertThrows
import org.junit.Test

class GraphTest {
  @Test
  fun readsDecodeNamesWithVtableAfterWeights() {
    val vt = 17 shl 20
    val b = ByteBuffer.allocate(200).order(ByteOrder.LITTLE_ENDIAN)
    b.putInt(0, 32).putShort(8, 20).putShort(26, 4).putInt(32, 24).putInt(36, 4)
    b.putInt(40, 1).putInt(44, 4).putInt(48, 48 - vt)
    b.putInt(52, 12).putInt(56, 16).putInt(60, 20)
    b.putInt(64, 1).putInt(68, 36).putInt(72, 1).putInt(76, 36)
    b.putInt(80, 6).position(84)
    b.put("decode".encodeToByteArray())
    b.putShort(92, 6).putShort(96, 4)
    b.putInt(104, 12).putInt(108, 12).putInt(112, 20).putInt(116, 12)
    b.putInt(120, 1).put(124, 'x'.code.toByte()).putInt(128, 1).put(132, 'y'.code.toByte())
    val file = File.createTempFile("decode", ".tflite")
    try {
      RandomAccessFile(file, "rw").use {
        it.write(b.array())
        it.seek(vt.toLong())
        it.write(byteArrayOf(10, 0, 16, 0, 4, 0, 8, 0, 12, 0))
      }
      val (inputs, outputs) = Graph.decodeNames(file)
      assertArrayEquals(arrayOf("x"), inputs)
      assertArrayEquals(arrayOf("y"), outputs)
    } finally {
      file.delete()
    }
  }

  private val graph = byteArrayOf(8, 0, 0, 0) + "TFL3".encodeToByteArray() + 1.toByte()

  private fun extract(bytes: ByteArray): ByteArray {
    val out = ByteArrayOutputStream()
    Graph.extract(bytes.inputStream(), out)
    return out.toByteArray()
  }

  private fun bundle(): ByteBuffer {
    val b = ByteBuffer.allocate(16400).order(ByteOrder.LITTLE_ENDIAN)
    b.put("LITERTLM".encodeToByteArray())
    b.putInt(8, 1).putLong(24, 136).putInt(32, 12)
    b.putShort(36, 8).putShort(42, 4).putInt(44, 8).putInt(48, 12)
    b.putShort(52, 6).putShort(56, 4).putInt(60, 8).putInt(64, 4)
    b.putInt(68, 1).putInt(72, 24)
    b.putShort(80, 12).putShort(86, 8).putShort(88, 16).putShort(90, 4)
    b.putInt(96, 16).put(100, 3).putLong(104, 16384).putLong(112, 16393)
    b.position(16384)
    b.put(graph)
    return b
  }

  @Test fun copiesStandaloneGraph() = assertArrayEquals(graph, extract(graph))

  @Test fun excludesBundlePadding() = assertArrayEquals(graph, extract(bundle().array()))

  private fun reject(bytes: ByteArray) {
    assertThrows(IOException::class.java) { extract(bytes) }
  }

  @Test fun rejectsUnknownFormat() = reject(ByteArray(64))

  @Test fun rejectsTruncatedGraph() = reject(bundle().array().copyOf(16390))

  @Test fun rejectsInvalidSpan() = reject(bundle().putLong(104, Long.MAX_VALUE).array())

  @Test fun rejectsInvalidRoot() = reject(bundle().putInt(32, Int.MAX_VALUE).array())

  @Test fun rejectsExternalWeights() = reject(bundle().put(100, 7).array())
}
