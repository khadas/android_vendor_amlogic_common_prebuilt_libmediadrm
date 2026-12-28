PRODUCT_PACKAGES += \
    libwvmediacas \
    liboemcrypto \
    e043cde0-61d0-11e5-9c26-0002a5d5c5ca \
    libdec_ca_wvcas \
    wvcas_iptv_test

ifeq ($(BOARD_BUILD_DRMPLAYER), true)
PRODUCT_PACKAGES += \
    libdec_ca_wvcas.system \
    wvcas_iptv_test_sys
endif
