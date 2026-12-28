// Copyright (C) 2026 Amlogic, Inc. All rights reserved.
//
// All information contained herein is Amlogic confidential.
//
// This software is provided to you pursuant to Software License
// Agreement (SLA) with Amlogic Inc ("Amlogic"). This software may be
// used only in accordance with the terms of this agreement.
//
// Redistribution and use in source and binary forms, with or without
// modification is strictly prohibited without prior written permission
// from Amlogic.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

/**
 * @file JNICasWrapper.h
 * @brief JNI Wrapper API for Conditional Access System (CAS) functionality
 *
 * This header file defines the JNI wrapper interface for CAS operations,
 * providing a bridge between Java CAS framework and native CAS plugins.
 * It handles CAS session management, descrambling control, and event callbacks.
 *
 * @section overview Overview
 *
 * The CAS JNI Wrapper provides the following functionality:
 * - CAS manager initialization and termination
 * - CAS plugin lifecycle management
 * - CAS session creation and management
 * - Descrambling control (start/stop)
 * - Command and event handling
 *
 * @section usage Usage Example
 * @code
 * // Initialize CAS manager
 * AM_CasManagerInit();
 *
 * // Create CAS plugin
 * CasHandle casHandle;
 * AM_CreateCasPlugin(&pluginInfo, clientId, &casHandle);
 *
 * // Open CAS session
 * CasSessionHandle sessionHandle;
 * AM_OpenCasSession(casHandle, &sessionInfo, &sessionHandle);
 *
 * // Start descrambling
 * AM_StartDescrambling(casHandle, sessionHandle);
 *
 * // Cleanup
 * AM_CloseCasSession(casHandle, sessionHandle);
 * AM_DestroyCasPlugin(casHandle);
 * AM_CasManagerTerm();
 * @endcode
 */

#ifndef AM_JNI_CAS_WRAPPER_H
#define AM_JNI_CAS_WRAPPER_H

#include "JNICasTypes.h"

#ifdef __cplusplus
extern "C" {
#endif

JCAS_JNI_RESULT AM_CasManagerInit();
JCAS_JNI_RESULT AM_GetDefaultCaSystemIds(int* caSystemIds);
bool AM_IsSystemIdSupported(int caSystemId);
JCAS_JNI_RESULT AM_CreateCasPlugin(AM_CasPluginInfo *casPluginInfo, int clientId, CasHandle *casHandle);
JCAS_JNI_RESULT AM_OpenCasSession(CasHandle casHandle, AM_CasSessionInfo *casSessionInfo,
        CasSessionHandle* casSessionHandle);
JCAS_JNI_RESULT AM_StartDescrambling(CasHandle casHandle, CasSessionHandle casSessionHandle);
JCAS_JNI_RESULT AM_StopDescrambling(CasHandle casHandle, CasSessionHandle casSessionHandle);
JCAS_JNI_RESULT AM_CloseCasSession(CasHandle casHandle, CasSessionHandle casSessionHandle);
JCAS_JNI_RESULT AM_DestroyCasPlugin(CasHandle casHandle);
JCAS_JNI_RESULT AM_CasManagerTerm();
JCAS_JNI_RESULT AM_SendCommand(CasHandle casHandle, int event, int arg, uint8_t* data, int dataLen);
JCAS_JNI_RESULT AM_SendSessionCommand(CasHandle casHandle, CasSessionHandle casSessionHandle, int event, int arg, uint8_t* data, int dataLen);

#ifdef __cplusplus
};
#endif

#endif //AM_JNI_CAS_WRAPPRE_H