plugins { id("com.android.application") }
android {
  namespace = "ex.sample"
  compileSdk = 35
  buildToolsVersion = "35.0.0"
  defaultConfig { applicationId = "ex.sample"; minSdk = 24; targetSdk = 35; versionCode = 1; versionName = "1" }
  compileOptions { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
}
