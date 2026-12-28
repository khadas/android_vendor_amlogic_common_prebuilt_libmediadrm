/*
 * Copyright (c) 2026 Amlogic, Inc. All rights reserved.
 *
 * This source code is subject to the terms and conditions defined in the
 * file 'LICENSE' which is part of this source code package.
 *
 * Description:
 */

package com.droidlogic.jcas;

import com.droidlogic.jcas.vendor.widevine.WidevineCasWrapperFactory;
import com.droidlogic.jcas.vendor.verimatrix.VerimatrixCasWrapperFactory;
import android.util.Log;

public class JCasBuilder {
    private static final String TAG = "JCasBuilder";
    public static CasWrapperFactory[] createCasWrapperFactory(String config) {
        Log.d(TAG, "config: " + config);
        return new CasWrapperFactory[] {
                new WidevineCasWrapperFactory(config),
                new VerimatrixCasWrapperFactory(config)
        };
    }
}
