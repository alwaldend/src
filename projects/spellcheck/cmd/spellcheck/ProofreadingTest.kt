package com.alwaldend.spellcheck

import org.junit.Assert.*
import org.junit.Test

class ProofreadingTest {
  @Test
  fun preferGpu() {
    val loaded = initializeEngine { backend ->
      assertEquals(InferenceBackend.GPU, backend)
      "accelerated"
    }
    assertEquals("accelerated", loaded.engine)
    assertEquals(InferenceBackend.GPU, loaded.backend)
  }

  @Test
  fun fallBackOnGpuFailure() {
    val attempts = mutableListOf<InferenceBackend>()
    val loaded = initializeEngine { backend ->
      attempts.add(backend)
      if (backend == InferenceBackend.GPU) error("GPU unavailable")
      "fallback"
    }
    assertEquals(listOf(InferenceBackend.GPU, InferenceBackend.CPU), attempts)
    assertEquals("fallback", loaded.engine)
    assertEquals(InferenceBackend.CPU, loaded.backend)
  }

  @Test(expected = IllegalArgumentException::class)
  fun propagateCpuFailure() {
    initializeEngine<Unit> { backend ->
      if (backend == InferenceBackend.GPU) throw UnsatisfiedLinkError()
      throw IllegalArgumentException("Invalid model")
    }
  }

  @Test
  fun countEachDisplayedText() {
    assertEquals("0 words", wordCountLabel("   \n"))
    assertEquals("1 word", wordCountLabel("  Hello! "))
    assertEquals("3 words", wordCountLabel("One\ntwo  three"))
  }

  @Test
  fun skipUnavailableMeasurements() {
    assertEquals("CPU · 850 ms", InferenceStats(InferenceBackend.CPU, 850, 0, Double.NaN).label())
    assertEquals(
        "GPU · 850 ms · 1 token", InferenceStats(InferenceBackend.GPU, 850, 1, 0.0).label())
    assertTrue(InferenceStats(InferenceBackend.GPU, 1234, 8, 4.5).label().endsWith("tok/s"))
  }

  @Test
  fun useOverrideUntilReset() {
    assertEquals("Keep names intact.", effectivePrompt("Keep names intact."))
    assertEquals(DEFAULT_PROMPT, effectivePrompt(null))
    assertTrue(effectivePrompt(null).startsWith("Correct spelling, grammar and punctuation."))
    assertEquals(DEFAULT_PROMPT, effectivePrompt("  "))
  }

  @Test
  fun preserveSelectionBoundaries() {
    assertEquals("  One.\nTwo!\t", correctedText("  one.\ntwo!\t", "\nOne.\nTwo!\n"))
  }

  @Test(expected = IllegalArgumentException::class)
  fun blankOutputCannotDeleteASelection() {
    correctedText("Keep this", "  \n")
  }
}
