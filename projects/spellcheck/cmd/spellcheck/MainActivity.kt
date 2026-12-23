package com.alwaldend.spellcheck

import android.os.Bundle
import android.view.Window
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.alwaldend.assets.android.AlwaldendTheme

internal val DraftInset = 16.dp

class MainActivity : ComponentActivity() {
  private var draft by mutableStateOf("")
  private var settings by mutableStateOf(CheckSettings(null, DEFAULT_PROMPT))

  override fun onResume() {
    super.onResume()
    settings = checkSettings()
  }

  @OptIn(ExperimentalMaterial3Api::class)
  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    requestWindowFeature(Window.FEATURE_NO_TITLE)
    draft = savedInstanceState?.getString("draft") ?: intent.selectedText().orEmpty()
    setContent {
      AlwaldendTheme {
        Surface(Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
          Column(
              Modifier.safeDrawingPadding().imePadding(),
              horizontalAlignment = Alignment.CenterHorizontally) {
                TopAppBar(
                    title = { Text("Spellcheck", Modifier.padding(start = DraftInset)) },
                    actions = { SettingsButton() },
                    modifier = Modifier.widthIn(max = 680.dp),
                    colors =
                        TopAppBarDefaults.topAppBarColors(
                            containerColor = MaterialTheme.colorScheme.background))
                DraftField(
                    draft,
                    settings,
                    Modifier.widthIn(max = 680.dp)
                        .fillMaxWidth()
                        .padding(start = DraftInset, end = DraftInset, bottom = 12.dp)) {
                      draft = it
                    }
              }
        }
      }
    }
  }

  override fun onSaveInstanceState(outState: Bundle) {
    outState.putString("draft", draft)
    super.onSaveInstanceState(outState)
  }
}
