//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.game.input

// jclass ScrollMapPlayerGameInput extends PlayerGameInput
// jfield ScrollMapPlayerGameInput inputProcessorArray border inputList isSingleKeyProcessing geographicMapInterface maxBottom maxRight scrollMapEvent
var ScrollMapPlayerGameInput__sinit int64 = 0
func ScrollMapPlayerGameInput__clinit() int64 {
    if (ScrollMapPlayerGameInput__sinit != 0) {
        return 0
    }
    ScrollMapPlayerGameInput__sinit = 1
    PlayerGameInput__clinit()
    return 0
    return 0
}
func ScrollMapPlayerGameInput__initFields(this int64) int64 {
    ScrollMapPlayerGameInput__uset_inputProcessorArray(this, jr_newArray(jgetf_MAX(InputFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    ScrollMapPlayerGameInput__uset_border(this, 150)
    if (jexc != 0) {
        return 0
    }
    ScrollMapPlayerGameInput__uset_isSingleKeyProcessing(this, jb(jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_SINGLE_KEY_REPEAT_PRESS(InputFeatureFactory__s_getInstance_0()))) || jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_SINGLE_KEY_PRESS(InputFeatureFactory__s_getInstance_0())))))
    if (jexc != 0) {
        return 0
    }
    ScrollMapPlayerGameInput__uset_scrollMapEvent(this, ScrollMapEvent__new_1(this))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__init_3(this int64, p_geographicMapInterface int64, p_list int64, p_playerInputId int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_list int64 = p_list
    _ = l_list
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        PlayerGameInput__init_3(this, l_list, BasicArrayListD__new_0(), l_playerInputId)
        if (jexc != 0) {
    return 0
    }
        ScrollMapPlayerGameInput__initFields(this)
        jm_initInputProcessors_0(this)
        if (jexc != 0) {
    return 0
    }
        ScrollMapPlayerGameInput__uset_geographicMapInterface(this, l_geographicMapInterface)
        ScrollMapPlayerGameInput__uset_inputList(this, l_list)
        jm_init_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__new_3(p_geographicMapInterface int64, p_list int64, p_playerInputId int64) int64 {
    ScrollMapPlayerGameInput__clinit()
    var this int64 = jnew(jcid_ScrollMapPlayerGameInput, jsize_ScrollMapPlayerGameInput)
    _ = this
    ScrollMapPlayerGameInput__init_3(this, p_geographicMapInterface, p_list, p_playerInputId)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScrollMapPlayerGameInput__m_move_2__pII(this int64, p_dx int64, p_dy int64) int64 {
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        var l_terrainTiledLayer int64 = jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this))
        _ = l_terrainTiledLayer
        if (jexc != 0) {
    return 0
    }
        jm_moveDXY_2__hII(l_terrainTiledLayer, ji(0 - l_dx), ji(0 - l_dy))
        if (jexc != 0) {
    return 0
    }
        jm_setDxDy_2__hII(ScrollMapPlayerGameInput__uget_scrollMapEvent(this), ji(0 - l_dx), ji(0 - l_dy))
        if (jexc != 0) {
    return 0
    }
        jm_fireEvent_1__hO(ScrollMapEventHandler__s_getInstance_0(), ScrollMapPlayerGameInput__uget_scrollMapEvent(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_init_0(this int64) int64 {
        ScrollMapPlayerGameInput__uset_maxBottom(this, jm_getSpecialHeight_0(this))
        if (jexc != 0) {
    return 0
    }
        ScrollMapPlayerGameInput__uset_maxRight(this, jm_getSpecialWidth_0(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_scrollMiddleX_0(this int64) int64 {
        var l_terrainTiledLayer int64 = jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this))
        _ = l_terrainTiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        jm_move_2__hII(this, ji(0 - jm_getXP_0(l_terrainTiledLayer)), 0)
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getWidth_0(l_terrainTiledLayer) < jm_getLastWidth_0(l_displayInfo))) {
            var l_diffX int64 = (jishr((ji(jm_getLastWidth_0(l_displayInfo) - jm_getWidth_0(l_terrainTiledLayer))), 1))
            _ = l_diffX
            if (jexc != 0) {
    return 0
    }
            jm_move_2__hII(this, ji(0 - l_diffX), 0)
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_diffX int64 = (jishr((ji(jm_getWidth_0(l_terrainTiledLayer) - jm_getLastWidth_0(l_displayInfo))), 1))
            _ = l_diffX
            if (jexc != 0) {
    return 0
    }
            jm_move_2__hII(this, l_diffX, 0)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_scrollY_1__pI(this int64, p_anchor int64) int64 {
    var l_anchor int64 = p_anchor
    _ = l_anchor
        var l_terrainTiledLayer int64 = jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this))
        _ = l_terrainTiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_anchor == Graphics__sget_TOP())) {
            jm_putF_3__hSOS(ScrollMapPlayerGameInput__uget_logUtil(this), jr_literal(&jls_ec57530a6ce6, "Top"), this, jr_literal(&jls_bfc65e066126, "scrollY"))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_anchor == Graphics__sget_BOTTOM())) {
            jm_putF_3__hSOS(ScrollMapPlayerGameInput__uget_logUtil(this), jr_literal(&jls_04051b477983, "Bottom"), this, jr_literal(&jls_bfc65e066126, "scrollY"))
            if (jexc != 0) {
    return 0
    }
            var l_diffY int64 = (ji(jm_getHeight_0(l_terrainTiledLayer) - jm_getLastHeight_0(l_displayInfo)))
            _ = l_diffY
            if (jexc != 0) {
    return 0
    }
            jm_move_2__hII(this, 0, l_diffY)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_anchor == Graphics__sget_VCENTER())) {
            jm_putF_3__hSOS(ScrollMapPlayerGameInput__uget_logUtil(this), jr_literal(&jls_9a21ac60028e, "Center"), this, jr_literal(&jls_bfc65e066126, "scrollY"))
            if (jexc != 0) {
    return 0
    }
            var l_diffY int64 = jidiv((ji(jm_getHeight_0(l_terrainTiledLayer) - jm_getLastHeight_0(l_displayInfo))), 2)
            _ = l_diffY
            if (jexc != 0) {
    return 0
    }
            jm_move_2__hII(this, 0, l_diffY)
            if (jexc != 0) {
    return 0
    }
        } else {
            jthrow(Exception__new_1(jr_literal(&jls_b512ad237896, "No Such Anchor Supported")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_up_0(this int64) int64 {
        var l_y int64 = ji(jm_getYP_0(jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this))) - 10)
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        if jt(jm_keepOnMapMinY_1__hI(this, l_y)) {
            jm_move_2__hII(this, 0, (-10))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_down_0(this int64) int64 {
        var l_y int64 = ji(ji(0 - jm_getYP_0(jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this)))) + 10)
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        if jt(jm_keepOnMapMaxY_1__hI(this, l_y)) {
            jm_move_2__hII(this, 0, 10)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_right_0(this int64) int64 {
        var l_x int64 = ji(jm_getYP_0(jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this))) + 10)
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        if jt(jm_keepOnMapMinX_1__hI(this, l_x)) {
            jm_move_2__hII(this, 10, 0)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_left_0(this int64) int64 {
        var l_x int64 = ji(ji(0 - jm_getYP_0(jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this)))) - 10)
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        if jt(jm_keepOnMapMaxX_1__hI(this, l_x)) {
            jm_move_2__hII(this, (-10), 0)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_initInputProcessors_0(this int64) int64 {
        jr_aset(ScrollMapPlayerGameInput__uget_inputProcessorArray(this), Canvas__sget_UP(), ScrollMapUpGameInputProcessor__new_1(this))
        if (jexc != 0) {
    return 0
    }
        jr_aset(ScrollMapPlayerGameInput__uget_inputProcessorArray(this), Canvas__sget_DOWN(), ScrollMapDownGameInputProcessor__new_1(this))
        if (jexc != 0) {
    return 0
    }
        jr_aset(ScrollMapPlayerGameInput__uget_inputProcessorArray(this), Canvas__sget_KEY_NUM9(), ScrollMapRightGameInputProcessor__new_1(this))
        if (jexc != 0) {
    return 0
    }
        jr_aset(ScrollMapPlayerGameInput__uget_inputProcessorArray(this), Canvas__sget_KEY_NUM7(), ScrollMapLeftGameInputProcessor__new_1(this))
        if (jexc != 0) {
    return 0
    }
        GameInputProcessorUtil__s_init_1__hA(ScrollMapPlayerGameInput__uget_inputProcessorArray(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_processInputKey_1__pI(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
        jm_processEvent_2__hUU(jr_aget(ScrollMapPlayerGameInput__uget_inputProcessorArray(this), l_key), AllBinaryGameLayerManager__s_getNullInstance_0(), GameKeyEvent__sget_NONE())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_processInput_1__pO(this int64, p_layerManager int64) int64 {
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
        for {
            var l_size int64 = jm_size_0(ScrollMapPlayerGameInput__uget_inputList(this))
            _ = l_size
            if (jexc != 0) {
    break
    }
            var l_key int64 = 0
            _ = l_key
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N82018 bool = true
_ = jfirst_N82018
                for {
                    if (!jfirst_N82018) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N82018 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                var l_gameKeyEvent int64 = jm_get_1__hI(ScrollMapPlayerGameInput__uget_inputList(this), l_index)
                _ = l_gameKeyEvent
                if (jexc != 0) {
    break
    }
                l_key = jm_getKey_0(l_gameKeyEvent)
                if (jexc != 0) {
    break
    }
                jm_processInputKey_1__hI(this, l_key)
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            if jt(ScrollMapPlayerGameInput__uget_isSingleKeyProcessing(this)) {
                jm_clear_0(this)
                if (jexc != 0) {
    break
    }
            } else {
                jm_update_0(this)
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(ScrollMapPlayerGameInput__uget_logUtil(this), jgetf_EXCEPTION(ScrollMapPlayerGameInput__uget_commonStrings(this)), this, jgetf_PROCESS_INPUT(ScrollMapPlayerGameInput__uget_gameInputStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_getSpecialHeight_0(this int64) int64 {
        var l_terrainTiledLayer int64 = jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this))
        _ = l_terrainTiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getHeight_0(l_terrainTiledLayer) > jm_getLastHeight_0(l_displayInfo))) {
            return ji(jm_getHeight_0(l_terrainTiledLayer) - jm_getLastHeight_0(l_displayInfo))
        } else {
            return ji(ji(jm_getLastHeight_0(l_displayInfo) - jm_getHeight_0(l_terrainTiledLayer)) + jm_getCellHeight_0(l_terrainTiledLayer))
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_getSpecialWidth_0(this int64) int64 {
        var l_terrainTiledLayer int64 = jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this))
        _ = l_terrainTiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getWidth_0(l_terrainTiledLayer) > jm_getLastWidth_0(l_displayInfo))) {
            return ji(jm_getWidth_0(l_terrainTiledLayer) - jm_getLastWidth_0(l_displayInfo))
        } else {
            return ji(ji(jm_getLastWidth_0(l_displayInfo) - jm_getWidth_0(l_terrainTiledLayer)) + jm_getCellWidth_0(l_terrainTiledLayer))
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_keepOnMapMaxY_1__pI(this int64, p_newY int64) int64 {
    var l_newY int64 = p_newY
    _ = l_newY
        var l_y int64 = jm_getYP_0(jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this)))
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_y > ji(ScrollMapPlayerGameInput__uget_maxBottom(this) + ScrollMapPlayerGameInput__uget_border(this)))) {
            return 0
        } else {
            return 1
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_keepOnMapMinY_1__pI(this int64, p_newY int64) int64 {
    var l_newY int64 = p_newY
    _ = l_newY
        var l_y int64 = jm_getYP_0(jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this)))
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_y < ji(0 - ScrollMapPlayerGameInput__uget_border(this)))) {
            return 0
        } else {
            return 1
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_keepOnMapMaxX_1__pI(this int64, p_newX int64) int64 {
    var l_newX int64 = p_newX
    _ = l_newX
        var l_x int64 = jm_getXP_0(jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this)))
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_x < ji(ji(0 - ScrollMapPlayerGameInput__uget_maxRight(this)) - ScrollMapPlayerGameInput__uget_border(this)))) {
            return 0
        } else {
            return 1
        }
    return 0
    return 0
}
func ScrollMapPlayerGameInput__m_keepOnMapMinX_1__pI(this int64, p_newX int64) int64 {
    var l_newX int64 = p_newX
    _ = l_newX
        var l_x int64 = jm_getXP_0(jm_getAllBinaryTiledLayer_0(ScrollMapPlayerGameInput__uget_geographicMapInterface(this)))
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_x > ScrollMapPlayerGameInput__uget_border(this))) {
            return 0
        } else {
            return 1
        }
    return 0
    return 0
}
var jls_ec57530a6ce6 int64 = 0
var jls_bfc65e066126 int64 = 0
var jls_04051b477983 int64 = 0
var jls_9a21ac60028e int64 = 0
var jls_b512ad237896 int64 = 0

