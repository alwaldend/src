package com.alwaldend.spellcheck

import android.app.Activity
import android.content.Intent
import android.os.Bundle

// Both selection processing and the editor use the same pass-through until inference lands.
internal fun spellcheck(text: String): String = text

internal fun Intent.selectedText(): String? =
    if (action == Intent.ACTION_PROCESS_TEXT)
        getCharSequenceExtra(Intent.EXTRA_PROCESS_TEXT)?.toString()
    else null

class SpellcheckActivity : Activity() {
  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    intent.selectedText()?.let { text ->
      if (intent.getBooleanExtra(Intent.EXTRA_PROCESS_TEXT_READONLY, true)) {
        openDraft(text)
      } else {
        setResult(RESULT_OK, Intent().putExtra(Intent.EXTRA_PROCESS_TEXT, spellcheck(text)))
      }
    }
    finish()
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
