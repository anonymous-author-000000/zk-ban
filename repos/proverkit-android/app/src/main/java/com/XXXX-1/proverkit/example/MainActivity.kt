package com.XXXX-1.proverkit.example

import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.ui.Modifier
import com.XXXX-1.proverkit.AbstractProver
import com.XXXX-1.proverkit.identification.phone_auth.PhoneNumberAuthActivity
import com.XXXX-1.proverkit.ui.theme.ProverKitTheme

class MainActivity : com.XXXX-1.proverkit.LaunchActivity<Passing>(
    SampleProver(),
    PhoneNumberAuthActivity::class.java
) {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            ProverKitTheme {
                Scaffold(modifier = Modifier.fillMaxSize()) { _ ->
                    Text(
                        text = "Hello!",
                        modifier = Modifier
                    )
                }
            }
        }
    }
}
