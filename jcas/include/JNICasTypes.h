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
 * @file JNICasTypes.h
 * @brief JNI CAS type definitions for CAS system
 *
 * This header file defines types, structures, and enumerations used in the
 * Conditional Access System (CAS) JNI interface.
 */
#ifndef AM_JNI_CAS_TYPES_H
#define AM_JNI_CAS_TYPES_H

#include <stdbool.h>

/**
 * @def MAX_PRIVATE_DATA_SIZE
 * @brief Maximum size of private data buffer in bytes
 */
#define MAX_PRIVATE_DATA_SIZE 512

/**
 * @def MAX_SCRAMBLED_ES_NUM
 * @brief Maximum number of scrambled elementary streams supported
 */
#define MAX_SCRAMBLED_ES_NUM 32

/**
 * @def MAX_CAS_ID_NUM
 * @brief Maximum number of CAS IDs supported
 */
#define MAX_CAS_ID_NUM 8

/**
 * @def INVALID_CAS_HANDLE
 * @brief Invalid CAS handle value
 */
#define INVALID_CAS_HANDLE 0

/**
 * @typedef CasHandle
 * @brief Handle to a CAS instance
 *
 * This handle uniquely identifies a CAS instance in the system.
 * It should be used for all CAS-level operations.
 */
typedef size_t CasHandle;

/**
 * @typedef CasSessionHandle
 * @brief Handle to a CAS session
 *
 * This handle uniquely identifies a CAS session within a CAS instance.
 * It should be used for all session-level operations.
 */
typedef size_t CasSessionHandle;

/**
 * @enum JCAS_JNI_RESULT
 * @brief JNI CAS operation result codes
 *
 * These codes indicate the success or failure of CAS operations.
 */
typedef enum {
    /** @brief Operation completed successfully */
    AM_CAS_JNI_OK  = 0,

    /** @brief Base error code for all JNI CAS errors */
    AM_CAS_JNI_ERR_BASE = 100,

    /** @brief General error occurred */
    AM_CAS_JNI_ERR = AM_CAS_JNI_ERR_BASE,

    /** @brief Invalid parameter provided */
    AM_CAS_JNI_PARAM_ERR = AM_CAS_JNI_ERR_BASE + 1,

    /** @brief Function is not implemented */
    AM_CAS_JNI_NOT_IMPLEMENT_ERR = AM_CAS_JNI_ERR_BASE + 2,

    /** @brief Invalid status for the requested operation */
    AM_CAS_JNI_STATUS_ERR = AM_CAS_JNI_ERR_BASE + 3,

    /** @brief CAS system is not initialized */
    AM_CAS_JNI_NOT_INIT_ERR = AM_CAS_JNI_ERR_BASE + 4,
} JCAS_JNI_RESULT;

/**
 * @typedef CAS_Callback_t
 * @brief Callback function type for CAS events
 *
 * @param casHandle Handle to the CAS instance generating the event
 * @param event Event type identifier
 * @param args Additional event arguments
 * @param data Event-specific data buffer
 * @param dataLen Length of event data in bytes
 * @return Result code indicating callback success or failure
 *
 * This callback is invoked when CAS-level events occur.
 */
typedef JCAS_JNI_RESULT (*CAS_Callback_t)(CasHandle casHandle, int event, int args, uint8_t* data, int dataLen);

/**
 * @typedef CAS_SessionCallback_t
 * @brief Callback function type for CAS session events
 *
 * @param casHandle Handle to the CAS instance
 * @param sessionHandle Handle to the session generating the event
 * @param event Event type identifier
 * @param args Additional event arguments
 * @param data Event-specific data buffer
 * @param dataLen Length of event data in bytes
 * @return Result code indicating callback success or failure
 *
 * This callback is invoked when session-level events occur.
 */
typedef JCAS_JNI_RESULT (*CAS_SessionCallback_t)(CasHandle casHandle, CasSessionHandle sessionHandle, int event, int args, uint8_t* data, int dataLen);

/**
 * @enum SessionIntent
 * @brief Session intent types defining the use case for a CAS session
 */
typedef enum {
    /** @brief Live broadcast session for real-time content */
    LIVE,

    /** @brief Playback session for pre-recorded content */
    PLAYBACK,

    /** @brief Recording session for content capture */
    RECORD,

    /** @brief Timeshift session for time-delayed viewing */
    TIMESHIFT,
} SessionIntent;

/**
 * @enum ScramblingMode
 * @brief Scrambling algorithm modes supported by the CAS system
 */
typedef enum {
    /** @brief Reserved for future use */
    RESERVED = 0,

    /** @brief DVB Common Scrambling Algorithm version 1 */
    DVB_CSA1,

    /** @brief DVB Common Scrambling Algorithm version 2 */
    DVB_CSA2,

    /** @brief DVB Common Scrambling Algorithm version 3 - Standard profile */
    DVB_CSA3_STANDARD,

    /** @brief DVB Common Scrambling Algorithm version 3 - Minimal profile */
    DVB_CSA3_MINIMAL,

    /** @brief DVB Common Scrambling Algorithm version 3 - Enhanced profile */
    DVB_CSA3_ENHANCE,

    /** @brief DVB Common IPTV Scrambling Algorithm version 1 */
    DVB_CISSA_V1,

    /** @brief DVB Internet Downloadable Security Algorithm */
    DVB_IDSA,

    /** @brief MULTI2 algorithm */
    MULTI2,

    /** @brief AES-128 algorithm */
    AES128,

    /** @brief AES Electronic Codebook mode */
    AES_ECB,

    /** @brief AES SCTE-52 mode */
    AES_SCTE52,

    /** @brief Triple DES Electronic Codebook mode */
    TDES_ECB,

    /** @brief Triple DES SCTE-52 mode */
    TDES_SCTE52,

    /** @brief AES Cipher Block Chaining mode */
    AES_CBC,
} ScramblingMode;

/**
 * @enum CasEventType
 * @brief CAS event types categorizing different event sources
 */
typedef enum {
    /** @brief Raw event directly from MediaCas Plugin */
    CAS_EVENT_TYPE_RAW = 0,

    /** @brief Status event for TvInputManager integration */
    CAS_EVENT_TYPE_STATUS = 1,

    /** @brief Event from CAS vendor provider */
    CAS_EVENT_TYPE_PROVIDER = 2,

    /** @brief Content rating event for parental control */
    CAS_EVENT_TYPE_CONTENT_RATING = 3,
} CasEventType;

/**
 * @enum CasProviderEventType
 * @brief CAS provider event types for vendor-specific notifications
 */
typedef enum {
    /** @brief System information event */
    PROVIDER_EVENT_TYPE_SYSTEM_INFO = 0,

    /** @brief Entitlement information event */
    PROVIDER_EVENT_TYPE_ENTITLEMENT_INFO = 1,

    /** @brief Usage rules event */
    PROVIDER_EVENT_TYPE_USAGE_RULES = 2,

    /** @brief Fingerprint event */
    PROVIDER_EVENT_TYPE_FINGERPRINT = 3,

    /** @brief Watermarking event */
    PROVIDER_EVENT_TYPE_WATERMARKING = 4,

    /** @brief IRD command event */
    PROVIDER_EVENT_TYPE_IRD_COMMAND = 5,

    /** @brief Status event */
    PROVIDER_EVENT_TYPE_STATUS = 6,

    /** @brief Session status event */
    PROVIDER_EVENT_TYPE_SESSION_STATUS = 7,

    /** @brief Plugin status event */
    PROVIDER_EVENT_TYPE_PLUGIN_STATUS = 8,

    /** @brief Provision status event */
    PROVIDER_EVENT_TYPE_PROVISION_STATUS = 9,

    /** @brief License status event */
    PROVIDER_EVENT_TYPE_LICENSE_STATUS = 10,

    /** @brief Plugin version event */
    PROVIDER_EVENT_TYPE_PLUGIN_VERSION = 11,

    /** @brief Clear session event */
    PROVIDER_EVENT_TYPE_CLEAR_SESSION = 12,

    /** @brief Clear connection event */
    PROVIDER_EVENT_TYPE_CLEAR_CONNECTION = 13,

    /** @brief Extension information event */
    PROVIDER_EVENT_TYPE_EXTENSION_INFO = 14,

    /** @brief Unknown event type */
    PROVIDER_EVENT_TYPE_UNKNOWN = 99,

    /** @brief PVR metadata event */
    PROVIDER_EVENT_TYPE_PVR_METADATA = 0x111,
} CasProviderEventType;

/**
 * @struct AM_CasPluginInfo
 * @brief CAS plugin information structure
 *
 * This structure contains information required to initialize and configure
 * a CAS plugin instance.
 */
typedef struct {
    /** @brief Conditional Access system identifier */
    int caSystemId;

    /** @brief TIS (Trusted Information System) session identifier */
    int tisSessionId;

    /** @brief Session intent use case */
    SessionIntent tisUseCase;

    /** @brief CAS event callback function pointer */
    CAS_Callback_t casCallback;

    /** @brief CAS session event callback function pointer */
    CAS_SessionCallback_t casSessionCallback;
} AM_CasPluginInfo;

/**
 * @struct AM_CasSessionInfo
 * @brief CAS session information structure
 *
 * This structure contains configuration and state information for a CAS session.
 * It includes plugin information, scrambling parameters, and stream identifiers.
 */
typedef struct {
    /** @brief Plugin information for this session */
    AM_CasPluginInfo casPluginInfo;

    /** @brief ECM (Entitlement Control Message) PID */
    int ecmPid;

    /** @brief Scrambling algorithm mode for this session */
    ScramblingMode scramblingMode;

    /** @brief Flag indicating program-level scrambling (true) or elementary stream-level scrambling (false) */
    bool isProgramLevel;

    /** @brief Private data buffer for session-specific information */
    uint8_t privateData[MAX_PRIVATE_DATA_SIZE];

    /** @brief Length of valid data in privateData buffer */
    int privateDataLen;

    /** @brief Array of scrambled elementary stream PIDs */
    uint16_t scrambledEsPids[MAX_SCRAMBLED_ES_NUM];

    /** @brief Number of scrambled elementary streams in scrambledEsPids array */
    int scrambledEsNum;
} AM_CasSessionInfo;

#endif // AM_JNI_CAS_TYPES_H