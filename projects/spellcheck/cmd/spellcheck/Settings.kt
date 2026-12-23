package com.alwaldend.spellcheck

import android.content.ContentResolver
import android.content.Intent
import android.content.Intent.FLAG_GRANT_READ_URI_PERMISSION
import android.net.Uri
import android.os.Bundle
import android.provider.OpenableColumns
import android.text.format.Formatter
import android.view.Window
import androidx.activity.ComponentActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.*
import androidx.compose.ui.unit.dp
import com.alwaldend.assets.android.AlwaldendTheme
import kotlin.concurrent.thread

@Composable
internal fun SettingsButton() {
  val context = LocalContext.current
  IconButton(
      onClick = { context.startActivity(Intent(context, SettingsActivity::class.java)) },
      modifier = Modifier.padding(end = 8.dp).semantics { contentDescription = "Settings" }) {
        val ink = LocalContentColor.current
        Canvas(Modifier.size(24.dp)) {
          for (i in 0..2) {
            val y = (5 + 7 * i).dp.toPx()
            val x = (if (i == 1) 16 else 8).dp.toPx()
            drawLine(
                ink, Offset(3.dp.toPx(), y), Offset(21.dp.toPx(), y), 2.dp.toPx(), StrokeCap.Round)
            drawLine(
                ink,
                Offset(x, y - 2.dp.toPx()),
                Offset(x, y + 2.dp.toPx()),
                3.dp.toPx(),
                StrokeCap.Round)
          }
        }
      }
}

class SettingsActivity : ComponentActivity() {
  @OptIn(ExperimentalMaterial3Api::class)
  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    requestWindowFeature(Window.FEATURE_NO_TITLE)
    setContent {
      AlwaldendTheme {
        Surface(Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
          Column(
              Modifier.safeDrawingPadding(), horizontalAlignment = Alignment.CenterHorizontally) {
                TopAppBar(
                    title = { Text("Settings") },
                    modifier = Modifier.widthIn(max = 680.dp),
                    colors =
                        TopAppBarDefaults.topAppBarColors(
                            containerColor = MaterialTheme.colorScheme.background),
                    navigationIcon = {
                      IconButton(
                          onClick = { finish() },
                          modifier = Modifier.semantics { contentDescription = "Back" }) {
                            val ink = LocalContentColor.current
                            Canvas(Modifier.size(24.dp)) {
                              val left = Offset(4.dp.toPx(), center.y)
                              for (end in
                                  listOf(
                                      Offset(20.dp.toPx(), center.y),
                                      Offset(center.x, 4.dp.toPx()),
                                      Offset(center.x, 20.dp.toPx()))) {
                                drawLine(ink, left, end, 2.dp.toPx(), StrokeCap.Round)
                              }
                            }
                          }
                    })
                Column(
                    Modifier.widthIn(max = 680.dp)
                        .fillMaxWidth()
                        .verticalScroll(rememberScrollState())
                        .padding(16.dp)) {
                      Text(
                          "Models",
                          Modifier.padding(start = 16.dp, top = 8.dp, bottom = 12.dp),
                          style = MaterialTheme.typography.titleMedium)
                      ModelList()
                      PromptSettings()
                    }
              }
        }
      }
    }
  }
}

private data class ModelFile(val uri: Uri, val name: String?, val bytes: Long?)

private fun ContentResolver.modelFile(uri: Uri): ModelFile {
  val unavailable = ModelFile(uri, null, null)
  return try {
    query(uri, arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE), null, null, null)?.use {
      if (!it.moveToFirst()) unavailable
      else ModelFile(uri, it.getString(0), if (it.isNull(1)) null else it.getLong(1))
    } ?: unavailable
  } catch (_: RuntimeException) {
    // A provider can disappear even while its read grant is persisted.
    unavailable
  }
}

@Composable
private fun ModelList() {
  val context = LocalContext.current
  val resolver = context.contentResolver
  val preferences = remember { context.getSharedPreferences("models", 0) }
  var selected by remember { mutableStateOf(preferences.getString("selected", null)) }
  fun select(uri: Uri?) {
    if (selected != uri?.toString()) context.clearModelCache()
    selected = uri?.toString()
    preferences.edit().putString("selected", selected).apply()
  }
  var revision by remember { mutableIntStateOf(0) }
  var error by remember { mutableStateOf<String?>(null) }
  var models by remember(revision) { mutableStateOf<List<ModelFile>?>(null) }
  DisposableEffect(revision) {
    val worker =
        thread(name = "Model files") {
          models =
              resolver.persistedUriPermissions
                  .filter { it.isReadPermission }
                  .sortedByDescending { it.persistedTime }
                  .map { resolver.modelFile(it.uri) }
        }
    onDispose { worker.interrupt() }
  }
  val picker =
      rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        if (uri != null) {
          try {
            resolver.takePersistableUriPermission(uri, FLAG_GRANT_READ_URI_PERMISSION)
            error = null
            revision++
          } catch (_: SecurityException) {
            error = "Couldn’t keep access to this file. Choose a different file."
          }
        }
      }
  val active = models?.firstOrNull { it.uri.toString() == selected && it.name != null }
  Surface(shape = MaterialTheme.shapes.large, color = MaterialTheme.colorScheme.surface) {
    Column(Modifier.fillMaxWidth().selectableGroup()) {
      ModelChoice("No model", null, active == null, { select(null) })
      models?.forEach { model ->
        HorizontalDivider(Modifier.padding(horizontal = 16.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
          ModelChoice(
              model.name ?: "Unavailable file",
              model.bytes?.let { Formatter.formatFileSize(context, it) },
              active == model,
              { select(model.uri) },
              Modifier.weight(1f),
              model.name != null)
          IconButton(
              modifier =
                  Modifier.padding(end = 8.dp).semantics { contentDescription = "Remove model" },
              onClick = {
                try {
                  resolver.releasePersistableUriPermission(
                      model.uri, FLAG_GRANT_READ_URI_PERMISSION)
                  if (selected == model.uri.toString()) select(null)
                  error = null
                } catch (_: SecurityException) {
                  error = "Couldn’t remove the model."
                }
                revision++
              }) {
                val ink = MaterialTheme.colorScheme.onSurfaceVariant
                Canvas(Modifier.size(16.dp)) {
                  drawLine(
                      ink,
                      Offset.Zero,
                      Offset(size.width, size.height),
                      2.dp.toPx(),
                      StrokeCap.Round)
                  drawLine(
                      ink,
                      Offset(0f, size.height),
                      Offset(size.width, 0f),
                      2.dp.toPx(),
                      StrokeCap.Round)
                }
              }
        }
      }
      HorizontalDivider(Modifier.padding(horizontal = 16.dp))
      Row(
          Modifier.fillMaxWidth()
              .clickable(role = Role.Button) { picker.launch(arrayOf("*/*")) }
              .padding(horizontal = 20.dp)
              .heightIn(min = 60.dp),
          verticalAlignment = Alignment.CenterVertically) {
            val ink = MaterialTheme.colorScheme.primary
            Canvas(Modifier.size(24.dp)) {
              drawLine(
                  ink,
                  Offset(4.dp.toPx(), center.y),
                  Offset(20.dp.toPx(), center.y),
                  2.dp.toPx(),
                  StrokeCap.Round)
              drawLine(
                  ink,
                  Offset(center.x, 4.dp.toPx()),
                  Offset(center.x, 20.dp.toPx()),
                  2.dp.toPx(),
                  StrokeCap.Round)
            }
            Text(
                "Add model",
                Modifier.padding(start = 16.dp),
                style = MaterialTheme.typography.labelLarge)
          }
    }
  }
  error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
}

@Composable
private fun ModelChoice(
    name: String,
    detail: String?,
    selected: Boolean,
    onSelect: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true
) {
  Row(
      modifier
          .fillMaxWidth()
          .selectable(selected, enabled = enabled, role = Role.RadioButton, onClick = onSelect)
          .heightIn(min = 64.dp)
          .padding(start = 20.dp, end = 8.dp, top = 12.dp, bottom = 12.dp),
      verticalAlignment = Alignment.CenterVertically) {
        RadioButton(selected, onClick = null, enabled = enabled)
        Column(Modifier.padding(start = 16.dp)) {
          Text(name, style = MaterialTheme.typography.bodyLarge)
          if (detail != null)
              Text(
                  detail,
                  style = MaterialTheme.typography.bodySmall,
                  color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
      }
}

@Composable
private fun PromptSettings() {
  val context = LocalContext.current
  val preferences = remember { context.getSharedPreferences("models", 0) }
  var prompt by remember { mutableStateOf(context.checkSettings().prompt) }
  fun update(value: String) {
    prompt = value
    preferences
        .edit()
        .putString("prompt", value.takeUnless { it.isBlank() || it == DEFAULT_PROMPT })
        .apply()
  }
  Row(
      Modifier.fillMaxWidth().padding(top = 16.dp, start = 16.dp),
      verticalAlignment = Alignment.CenterVertically) {
        Text("Prompt", Modifier.weight(1f), style = MaterialTheme.typography.titleMedium)
        TextButton(onClick = { update(DEFAULT_PROMPT) }, enabled = prompt != DEFAULT_PROMPT) {
          Text("Reset to default")
        }
      }
  TextField(
      value = prompt,
      onValueChange = { update(it) },
      modifier = Modifier.fillMaxWidth().semantics { contentDescription = "Proofreading prompt" },
      minLines = 4,
      maxLines = 9,
      shape = MaterialTheme.shapes.large,
      placeholder = { Text("Use the default prompt") },
      colors =
          TextFieldDefaults.colors(
              focusedContainerColor = MaterialTheme.colorScheme.surface,
              unfocusedContainerColor = MaterialTheme.colorScheme.surface,
              focusedIndicatorColor = androidx.compose.ui.graphics.Color.Transparent,
              unfocusedIndicatorColor = androidx.compose.ui.graphics.Color.Transparent))
  Text(
      "Saved automatically. Leave blank to use the default.",
      Modifier.padding(16.dp),
      style = MaterialTheme.typography.bodyMedium,
      color = MaterialTheme.colorScheme.onSurfaceVariant)
}
