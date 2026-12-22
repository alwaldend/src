package com.alwaldend.src.projects.llama_android

import android.os.Build
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier

class MainActivity : ComponentActivity() {
  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    requestWindowFeature(android.view.Window.FEATURE_NO_TITLE)
    setContent {
      val dark = isSystemInDarkTheme()
      val colors =
          when {
            Build.VERSION.SDK_INT >= 31 ->
                if (dark) dynamicDarkColorScheme(this) else dynamicLightColorScheme(this)
            dark -> darkColorScheme()
            else -> lightColorScheme()
          }
      MaterialTheme(colorScheme = colors) {
        Surface(Modifier.fillMaxSize()) {
          Box(contentAlignment = Alignment.Center) {
            Text("Inference Android", style = MaterialTheme.typography.headlineMedium)
          }
        }
      }
    }
  }
}
