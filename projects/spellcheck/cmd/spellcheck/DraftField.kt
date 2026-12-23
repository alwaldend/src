package com.alwaldend.spellcheck

import android.os.Build
import android.widget.Toast
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.semantics.*
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.unit.dp

@Composable
internal fun DraftField(text: String, modifier: Modifier = Modifier, onEdit: (String) -> Unit) {
  val focus = remember { FocusRequester() }
  val keyboard = LocalSoftwareKeyboardController.current
  var pendingFocus by remember { mutableStateOf(true) }
  if (pendingFocus && LocalWindowInfo.current.isWindowFocused) {
    LaunchedEffect(Unit) {
      focus.requestFocus()
      keyboard?.show()
      pendingFocus = false
    }
  }
  val words = remember(text) { Regex("\\S+").findAll(text).count() }
  var cleared by remember { mutableStateOf<String?>(null) }
  val edit: (String) -> Unit = { value ->
    cleared = null
    onEdit(value)
  }
  Column(modifier, verticalArrangement = Arrangement.spacedBy(8.dp)) {
    Row(
        Modifier.fillMaxWidth().heightIn(min = 48.dp),
        verticalAlignment = Alignment.CenterVertically) {
          Text(
              if (words == 1) "1 word" else "$words words",
              Modifier.weight(1f).padding(start = DraftInset),
              style = MaterialTheme.typography.bodyMedium,
              color = MaterialTheme.colorScheme.onSurfaceVariant)
          if (text.isNotEmpty()) {
            TextButton(
                onClick = {
                  cleared = text
                  onEdit("")
                }) {
                  Text("Clear")
                }
          } else {
            cleared?.let { previous -> TextButton(onClick = { edit(previous) }) { Text("Undo") } }
          }
        }
    Column(
        Modifier.verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(8.dp)) {
          EditorField(text, Modifier.focusRequester(focus), edit)
          Text(
              "Spellchecked",
              Modifier.padding(start = DraftInset, top = 12.dp),
              style = MaterialTheme.typography.titleSmall)
          EditorField(spellcheck(text))
        }
  }
}

@Composable
private fun EditorField(
    text: String,
    modifier: Modifier = Modifier,
    onEdit: ((String) -> Unit)? = null
) {
  val readOnly = onEdit == null
  Box(Modifier.fillMaxWidth()) {
    TextField(
        value = text,
        onValueChange = { onEdit?.invoke(it) },
        readOnly = readOnly,
        modifier =
            modifier.fillMaxWidth().semantics {
              contentDescription = if (readOnly) "Spellchecked text" else "Text to check"
            },
        minLines = 4,
        maxLines = 10,
        shape = MaterialTheme.shapes.medium,
        colors =
            TextFieldDefaults.colors(
                focusedContainerColor = MaterialTheme.colorScheme.surface,
                unfocusedContainerColor = MaterialTheme.colorScheme.surfaceVariant,
                focusedIndicatorColor = Color.Transparent,
                unfocusedIndicatorColor = Color.Transparent),
        placeholder =
            if (readOnly) null
            else {
              { Text("Type or paste text…") }
            },
        // Reserve room for the clipboard action at the top right.
        trailingIcon = { Spacer(Modifier.width(48.dp)) })
    if (!readOnly || text.isNotEmpty())
        Box(Modifier.align(Alignment.TopEnd).padding(4.dp)) { ClipboardButton(text, onEdit) }
  }
}

@Composable
private fun ClipboardButton(text: String, onEdit: ((String) -> Unit)?) {
  val clipboard = LocalClipboardManager.current
  val context = LocalContext.current
  val paste = text.isEmpty()
  IconButton(
      onClick = {
        if (paste) {
          val pasted = clipboard.getText()?.text
          if (!pasted.isNullOrEmpty()) onEdit?.invoke(pasted)
          else Toast.makeText(context, "No text on the clipboard", Toast.LENGTH_SHORT).show()
        } else {
          clipboard.setText(AnnotatedString(text))
          if (Build.VERSION.SDK_INT < 33)
              Toast.makeText(context, "Copied to clipboard", Toast.LENGTH_SHORT).show()
        }
      },
      modifier =
          Modifier.semantics {
            contentDescription =
                when {
                  paste -> "Paste text"
                  onEdit == null -> "Copy spellchecked text"
                  else -> "Copy original text"
                }
          }) {
        val ink = LocalContentColor.current
        Canvas(Modifier.size(24.dp)) {
          val stroke = Stroke(2.dp.toPx())
          val radius = CornerRadius(2.dp.toPx())
          if (paste) {
            drawRoundRect(
                ink,
                Offset(4.dp.toPx(), 5.dp.toPx()),
                Size(16.dp.toPx(), 16.dp.toPx()),
                radius,
                style = stroke)
            drawRoundRect(
                ink, Offset(8.dp.toPx(), 2.dp.toPx()), Size(8.dp.toPx(), 6.dp.toPx()), radius)
          } else {
            drawRoundRect(
                ink,
                Offset(8.dp.toPx(), 7.dp.toPx()),
                Size(12.dp.toPx(), 14.dp.toPx()),
                radius,
                style = stroke)
            drawLine(
                ink,
                Offset(3.dp.toPx(), 16.dp.toPx()),
                Offset(3.dp.toPx(), 3.dp.toPx()),
                stroke.width)
            drawLine(
                ink,
                Offset(2.dp.toPx(), 3.dp.toPx()),
                Offset(15.dp.toPx(), 3.dp.toPx()),
                stroke.width)
          }
        }
      }
}
