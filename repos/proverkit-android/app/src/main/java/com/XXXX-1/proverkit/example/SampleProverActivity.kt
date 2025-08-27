package com.XXXX-1.proverkit.example
import android.os.Bundle
import com.XXXX-1.proverkit.ProverActivity


class SampleProverActivity : ProverActivity<Passing>(SampleProver()) {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val pass = Passing()
        run(pass)
    }
}


