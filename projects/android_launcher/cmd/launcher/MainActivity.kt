package com.alwaldend.src.projects.android_launcher

import android.content.pm.LauncherApps
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.lifecycle.lifecycleScope
import com.alwaldend.src.projects.android_launcher.ui.LauncherUi
import kotlinx.coroutines.launch

private val tag = MainActivity::class.simpleName

class MainActivity : ComponentActivity() {

  private lateinit var app: LauncherApplication
  private lateinit var packageCallback: LauncherApps.Callback

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)

    app = (application as LauncherApplication).init(this)

    packageCallback =
        app.manager.addCallback(
            onChanged = { packageName ->
              lifecycleScope.launch {
                val changedApp = app.manager.getApp(packageName)
                if (changedApp == null) {
                  app.stateRepo.removeApp(packageName)
                } else {
                  app.stateRepo.reloadApp(changedApp)
                }
              }
            },
            onRemoved = { packageName ->
              lifecycleScope.launch { app.stateRepo.removeApp(packageName) }
            })

    lifecycleScope.launch {
      app.stateRepo.reloadState(
          newApps = app.manager.fetchAllApps(), isHomeApp = app.manager.isHomeApp())
      setContent { LauncherUi() }
    }
  }

  override fun onResume() {
    super.onResume()
    lifecycleScope.launch { app.stateRepo.updateIsHomeApp(app.manager.isHomeApp()) }
  }

  override fun onDestroy() {
    app.manager.removeCallback(packageCallback)
    super.onDestroy()
  }
}
