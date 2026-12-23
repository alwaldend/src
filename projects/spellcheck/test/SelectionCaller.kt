package com.alwaldend.spellcheck.test

import android.app.Activity
import android.content.Intent
import android.os.Bundle
import android.widget.TextView

class SelectionCaller : Activity() {
  private val sample = "  Mispeld text.\n"

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    if (savedInstanceState != null) return
    val request =
        Intent(Intent.ACTION_PROCESS_TEXT).apply {
          type = "text/plain"
          setPackage("com.alwaldend.spellcheck")
          putExtra(Intent.EXTRA_PROCESS_TEXT, sample)
          if (intent.hasExtra("readonly")) {
            putExtra(Intent.EXTRA_PROCESS_TEXT_READONLY, intent.getBooleanExtra("readonly", true))
          }
        }
    val actions = packageManager.queryIntentActivities(request, 0).map { it.activityInfo }
    check(
        actions.map { it.loadLabel(packageManager).toString() } ==
            listOf("Spellcheck", "Open Spellcheck"))
    val action =
        actions.single {
          it.loadLabel(packageManager).toString() == intent.getStringExtra("action")
        }
    startActivityForResult(request.setClassName(action.packageName, action.name), 1)
  }

  override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
    super.onActivityResult(requestCode, resultCode, data)
    val result = data?.getCharSequenceExtra(Intent.EXTRA_PROCESS_TEXT)?.toString()
    val passed =
        if (intent.getBooleanExtra("expectCancel", false) ||
            intent.getBooleanExtra("readonly", true) ||
            intent.getStringExtra("action") == "Open Spellcheck")
            resultCode == RESULT_CANCELED && result == null
        else
            resultCode == RESULT_OK &&
                result == (intent.getStringExtra("expected")?.let { "  $it\n" } ?: sample)
    setContentView(
        TextView(this).apply { text = if (passed) "Selection passed" else "Selection failed" })
  }
}
