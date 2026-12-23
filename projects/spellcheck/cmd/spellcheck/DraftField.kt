package com.alwaldend.spellcheck

import android.os.Build
import android.widget.Toast
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.MotionDurationScale
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.semantics.*
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.unit.dp

@Composable
internal fun DraftField(
    text: String,
    settings: CheckSettings,
    modifier: Modifier = Modifier,
    onEdit: (String) -> Unit
) {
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
  var cleared by remember { mutableStateOf<String?>(null) }
  val edit: (String) -> Unit = { value ->
    cleared = null
    onEdit(value)
  }
  BoxWithConstraints(modifier.fillMaxHeight()) {
    // Only the smallest windows need an outer scroll area. Text scrolls within each field.
    val minHeight =
        232.dp +
            with(LocalDensity.current) { MaterialTheme.typography.bodyLarge.lineHeight.toDp() * 2 }
    Column(Modifier.verticalScroll(rememberScrollState()).height(maxOf(maxHeight, minHeight))) {
      Row(
          Modifier.fillMaxWidth().heightIn(min = 48.dp),
          verticalAlignment = Alignment.CenterVertically) {
            Text(
                "Input",
                Modifier.padding(horizontal = DraftInset),
                style = MaterialTheme.typography.titleMedium)
            Spacer(Modifier.weight(1f))
            val previous = cleared
            if (text.isNotEmpty() || previous != null) {
              ClearButton(undo = previous != null) {
                if (previous != null) edit(previous)
                else {
                  cleared = text
                  onEdit("")
                }
              }
            }
            ClipboardButton(text, edit)
          }
      EditorField(text, Modifier.weight(1f), focus = focus, onEdit = edit)
      Spacer(Modifier.height(8.dp))
      CheckedField(text, settings)
    }
  }
}

@Composable
private fun ColumnScope.CheckedField(text: String, settings: CheckSettings) {
  val context = LocalContext.current
  val checking = settings.model != null && text.isNotBlank()
  var last by remember(settings.model, checking) { mutableStateOf(CheckResult.Ready("")) }
  var result by remember(text, settings) { mutableStateOf<CheckResult>(CheckResult.Running) }
  val output = if (checking) last.text else text
  if (checking) {
    DisposableEffect(text, settings) {
      val check = LocalCheck()
      check.start(context, settings, text) {
        if (it is CheckResult.Ready) last = it
        result = it
      }
      onDispose { check.cancel() }
    }
  }
  Row(
      Modifier.fillMaxWidth().heightIn(min = 48.dp).padding(start = DraftInset),
      verticalAlignment = Alignment.CenterVertically,
      horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Text("Spellchecked", style = MaterialTheme.typography.titleMedium)
        if (checking && result == CheckResult.Running) {
          if (animationsEnabled()) {
            CircularProgressIndicator(
                Modifier.size(16.dp).semantics { contentDescription = "Checking text" },
                strokeWidth = 2.dp)
          } else {
            Text(
                "Checking…",
                Modifier.semantics { liveRegion = LiveRegionMode.Polite },
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant)
          }
        }
        Spacer(Modifier.weight(1f))
        if (output.isNotEmpty()) ClipboardButton(output, null)
      }
  EditorField(output, Modifier.weight(1f), stats = last.stats)
  (result as? CheckResult.Error)?.let {
    Text(
        it.message,
        Modifier.padding(horizontal = DraftInset, vertical = 4.dp),
        style = MaterialTheme.typography.bodySmall,
        color = MaterialTheme.colorScheme.error)
  }
}

@Composable
private fun EditorField(
    text: String,
    modifier: Modifier,
    focus: FocusRequester? = null,
    onEdit: ((String) -> Unit)? = null,
    stats: InferenceStats? = null
) {
  val readOnly = onEdit == null
  var focused by remember { mutableStateOf(false) }
  val words = remember(text) { wordCountLabel(text) }
  Surface(
      modifier.fillMaxWidth(),
      shape = MaterialTheme.shapes.medium,
      color =
          if (focused) MaterialTheme.colorScheme.surface
          else MaterialTheme.colorScheme.surfaceVariant) {
        Column {
          Box(Modifier.fillMaxWidth().weight(1f)) {
            if (focus != null) {
              val keyboard = LocalSoftwareKeyboardController.current
              // A full-height TextField maps taps below the draft onto its last line.
              Spacer(
                  Modifier.matchParentSize().pointerInput(focus, keyboard) {
                    detectTapGestures(
                        onTap = {
                          focus.requestFocus()
                          keyboard?.show()
                        })
                  })
            }
            TextField(
                value = text,
                onValueChange = { onEdit?.invoke(it) },
                readOnly = readOnly,
                modifier =
                    (if (readOnly) Modifier.fillMaxSize() else Modifier.fillMaxWidth())
                        .then(if (focus == null) Modifier else Modifier.focusRequester(focus))
                        .onFocusChanged { focused = it.isFocused }
                        .semantics {
                          contentDescription =
                              if (readOnly) "Spellchecked text" else "Text to check"
                        },
                colors =
                    TextFieldDefaults.colors(
                        focusedContainerColor = Color.Transparent,
                        unfocusedContainerColor = Color.Transparent,
                        focusedIndicatorColor = Color.Transparent,
                        unfocusedIndicatorColor = Color.Transparent),
                placeholder =
                    if (readOnly) null
                    else {
                      { Text("Type or paste text…") }
                    })
          }
          Row(
              Modifier.fillMaxWidth().padding(start = DraftInset, end = DraftInset, bottom = 10.dp),
              horizontalArrangement = Arrangement.spacedBy(8.dp),
              verticalAlignment = Alignment.Bottom) {
                val style = MaterialTheme.typography.bodySmall
                val color = MaterialTheme.colorScheme.onSurfaceVariant
                Text(words, style = style, color = color)
                if (stats != null)
                    Text(
                        stats.label(),
                        Modifier.weight(1f),
                        style = style,
                        color = color,
                        textAlign = androidx.compose.ui.text.style.TextAlign.End)
              }
        }
      }
}

@Composable
private fun ClearButton(undo: Boolean, onClick: () -> Unit) {
  IconButton(
      onClick = onClick,
      modifier =
          Modifier.semantics { contentDescription = if (undo) "Undo clear" else "Clear input" }) {
        val ink = LocalContentColor.current
        val path =
            remember(undo) {
              Path().apply {
                if (undo) {
                  moveTo(8f, 3f)
                  lineTo(3f, 8f)
                  lineTo(8f, 13f)
                  moveTo(3f, 8f)
                  lineTo(15f, 8f)
                  cubicTo(23f, 8f, 23f, 20f, 15f, 20f)
                  lineTo(7f, 20f)
                } else {
                  moveTo(6f, 6f)
                  lineTo(18f, 18f)
                  moveTo(18f, 6f)
                  lineTo(6f, 18f)
                }
              }
            }
        Canvas(Modifier.size(24.dp)) {
          scale(size.width / 24f, pivot = Offset.Zero) {
            drawPath(
                path,
                ink,
                style = Stroke(width = 2f, cap = StrokeCap.Round, join = StrokeJoin.Round))
          }
        }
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

@Composable
internal fun animationsEnabled(): Boolean {
  val scale = rememberCoroutineScope().coroutineContext[MotionDurationScale]
  return (scale?.scaleFactor ?: 1f) > 0f
}
