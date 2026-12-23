package com.alwaldend.spellcheck

import android.app.Activity
import android.content.Intent
import android.os.Bundle
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.material3.*
import com.alwaldend.assets.android.AlwaldendTheme

internal fun Intent.selectedText(): String? =
    if (action == Intent.ACTION_PROCESS_TEXT)
        getCharSequenceExtra(Intent.EXTRA_PROCESS_TEXT)?.toString()
    else null

class SpellcheckActivity : ComponentActivity() {
  private val check = LocalCheck()

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    val text = intent.selectedText()
    if (text == null || intent.getBooleanExtra(Intent.EXTRA_PROCESS_TEXT_READONLY, true)) {
      if (text != null) openDraft(text)
      finish()
      return
    }
    val settings = checkSettings()
    if (settings.model != null && text.isNotBlank()) {
      setContent {
        AlwaldendTheme {
          AlertDialog(
              onDismissRequest = { finish() },
              title = { Text("Checking text…") },
              text =
                  if (animationsEnabled()) {
                    { LinearProgressIndicator() }
                  } else null,
              confirmButton = { TextButton(onClick = { finish() }) { Text("Cancel") } })
        }
      }
    }
    check.start(this, settings, text) { result ->
      if (isFinishing || isDestroyed) return@start
      when (result) {
        is CheckResult.Ready ->
            setResult(RESULT_OK, Intent().putExtra(Intent.EXTRA_PROCESS_TEXT, result.text))
        is CheckResult.Error -> Toast.makeText(this, result.message, Toast.LENGTH_LONG).show()
        CheckResult.Running -> return@start
      }
      finish()
    }
  }

  override fun onDestroy() {
    check.cancel()
    super.onDestroy()
  }
}

class OpenSpellcheckActivity : Activity() {
  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    intent.selectedText()?.let { openDraft(it) }
    finish()
  }
}

// Selection actions run in the caller's task. Start a separate document for each draft.
private fun Activity.openDraft(text: String) {
  startActivity(
      Intent(this, MainActivity::class.java).apply {
        action = Intent.ACTION_PROCESS_TEXT
        putExtra(Intent.EXTRA_PROCESS_TEXT, text)
        addFlags(Intent.FLAG_ACTIVITY_NEW_DOCUMENT or Intent.FLAG_ACTIVITY_MULTIPLE_TASK)
      })
}
