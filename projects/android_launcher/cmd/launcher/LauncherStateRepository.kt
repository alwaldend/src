package com.alwaldend.src.projects.android_launcher

import android.util.Log
import androidx.datastore.core.CorruptionException
import androidx.datastore.core.DataStore
import androidx.datastore.core.Serializer
import com.alwaldend.src.projects.android_launcher.Model.Settings
import java.io.InputStream
import java.io.OutputStream
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map

private val tag = LauncherStateRepository::class.simpleName

class LauncherStateRepository(private val dataStore: DataStore<Model.State>) {

  private val tag = LauncherStateRepository::class.simpleName

  fun observeState(): Flow<Result<Model.State>> {
    return dataStore.data.map { Result.success(it) }.catch { emit(Result.failure(it)) }
  }

  suspend fun stateOrThrow(): Model.State {
    return observeState().first().getOrThrow()
  }

  suspend fun updateSettings(action: Settings.Builder.() -> Unit): Settings {
    val newState = update { settings = settings.toBuilder().apply(action).build() }
    return newState.settings
  }

  suspend fun updateIsHomeApp(value: Boolean) {
    update { isHomeApp = value }
  }

  suspend fun setIsHidden(packageName: String, isHidden: Boolean) {
    update {
      val app = apps.appsMap[packageName] ?: return@update
      setApps(apps.toBuilder().putApps(packageName, app.toBuilder().setIsHidden(isHidden).build()))
    }
  }

  suspend fun removeApp(packageName: String) {
    update {
      if (apps.appsMap.containsKey(packageName)) {
        setApps(apps.toBuilder().removeApps(packageName))
      }
    }
  }

  suspend fun setShowHiddenApps(showHiddenApps: Boolean) {
    update { this.showHiddenApps = showHiddenApps }
  }

  suspend fun reloadApp(app: Model.App) {
    if (app.packageName.length == 0) {
      Log.w(tag, "empty package name for some reason, refusing to update app: ${app}")
      return
    }
    updateApp(app.packageName) { mergeFrom(app) }
  }

  suspend fun resetSettings(): Settings {
    return updateSettings { mergeFrom(Defaults.Settings) }
  }

  suspend fun updateSettingsFromInputStream(stream: InputStream): Settings {
    val bytes = stream.readBytes()
    val legacy =
        try {
          Model.State.parseFrom(bytes)
        } catch (_: com.google.protobuf.InvalidProtocolBufferException) {
          null
        }
    val restored = if (legacy?.hasSettings() == true) legacy.settings else Settings.parseFrom(bytes)
    return update { settings = restored }.settings
  }

  suspend fun reloadState(newApps: Model.Apps, isHomeApp: Boolean) {
    update {
      val updatedApps =
          newApps.appsMap
              .map { (name, app) ->
                val isHidden = apps.getAppsOrDefault(name, app).isHidden
                name to app.toBuilder().setIsHidden(isHidden).build()
              }
              .toMap()
      clearApps()
      setApps(Model.Apps.newBuilder().putAllApps(updatedApps))
      this.isHomeApp = isHomeApp
    }
  }

  private suspend fun update(action: Model.State.Builder.() -> Unit): Model.State {
    return dataStore.updateData { it.toBuilder().apply(action).build() }
  }

  private suspend fun updateApp(packageName: String, action: Model.App.Builder.() -> Unit) {
    update {
      val existingApp = apps.appsMap[packageName] ?: Model.App.getDefaultInstance()
      val newApp = existingApp.toBuilder().apply(action).build()
      setApps(apps.toBuilder().putApps(packageName, newApp))
    }
  }
}

object LauncherStateSerializer : Serializer<Model.State> {
  override val defaultValue = Defaults.State

  override suspend fun readFrom(input: InputStream): Model.State {
    try {
      return Model.State.parseFrom(input)
    } catch (e: Throwable) {
      throw CorruptionException("Could not parse input stream", e)
    }
  }

  override suspend fun writeTo(t: Model.State, output: OutputStream) {
    try {
      t.writeTo(output)
    } catch (e: Throwable) {
      throw CorruptionException("Could write to output", e)
    }
  }
}

object Defaults {
  val AppCardSettings: Settings.AppCard =
      Model.Settings.AppCard.newBuilder()
          .setPadding(0)
          .setLabelRemoveSpaces(true)
          .setTextStyle(Model.Settings.TextStyle.HeadlineSmall)
          .setLabelLowercase(true)
          .setTextColor(Model.Settings.TextColor.Unspecified)
          .setFontFamily(Model.Settings.FontFamily.Monospace)
          .build()

  val LayoutSettings: Settings.Layout =
      Model.Settings.Layout.newBuilder()
          .setHorizontalArrangement(Model.Settings.HorizontalArrangement.HorizontalStart)
          .setVerticalArrangement(Model.Settings.VerticalArrangement.VerticalSpaceBetween)
          .setSortBy(Model.Settings.SortBy.SortByLabel)
          .setReverseOrder(false)
          .setHorizontalPadding(0)
          .setVerticalPadding(0)
          .build()

  val Settings: Settings =
      Model.Settings.newBuilder().setAppCard(AppCardSettings).setLayout(LayoutSettings).build()

  val State: Model.State =
      Model.State.getDefaultInstance()
          .toBuilder()
          .setSettings(Settings)
          .setIsHomeApp(false)
          .setShowHiddenApps(false)
          .build()
}
