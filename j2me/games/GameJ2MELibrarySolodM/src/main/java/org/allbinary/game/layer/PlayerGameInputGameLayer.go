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
// jpackage org.allbinary.game.layer

// jclass PlayerGameInputGameLayer extends AllBinaryGameLayer implements PlayerGameInputCompositeInterface
// jfield PlayerGameInputGameLayer playerGameInput
var PlayerGameInputGameLayer__sinit int64 = 0
func PlayerGameInputGameLayer__clinit() int64 {
    if (PlayerGameInputGameLayer__sinit != 0) {
        return 0
    }
    PlayerGameInputGameLayer__sinit = 1
    AllBinaryGameLayer__clinit()
    return 0
    return 0
}
func PlayerGameInputGameLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func PlayerGameInputGameLayer__init_1(this int64, p_playerInputId int64) int64 {
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        AllBinaryGameLayer__init_3(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Rectangle__new_3(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), 0, 0), StaticViewPosition__new_3(0, 0, 0))
        if (jexc != 0) {
    return 0
    }
        PlayerGameInputGameLayer__initFields(this)
        PlayerGameInputGameLayer__uset_playerGameInput(this, PlayerGameInput__new_3(jm_getGameKeyEventList_0(this), BasicArrayListD__new_0(), l_playerInputId))
        if (jexc != 0) {
    return 0
    }
        var l_canvasStrings int64 = CanvasStrings__s_getInstance_0()
        _ = l_canvasStrings
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(PlayerGameInputGameLayer__uget_logUtil(this), jr_literal(&jls_021131039156, "Danger Danger Danger: Should Not Be Called Except For Testing Input"), this, jgetf_PAINT(l_canvasStrings))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PlayerGameInputGameLayer__new_1(p_playerInputId int64) int64 {
    PlayerGameInputGameLayer__clinit()
    var this int64 = jnew(jcid_PlayerGameInputGameLayer, jsize_PlayerGameInputGameLayer)
    _ = this
    PlayerGameInputGameLayer__init_1(this, p_playerInputId)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PlayerGameInputGameLayer__m_getPlayerGameInput_0(this int64) int64 {
        return PlayerGameInputGameLayer__uget_playerGameInput(this)
    return 0
    return 0
}
func PlayerGameInputGameLayer__m_initInputProcessors_0(this int64) int64 {
    return 0
    return 0
}
func PlayerGameInputGameLayer__m_processInput_1__pO(this int64, p_myManager int64) int64 {
    var l_myManager int64 = p_myManager
    _ = l_myManager
    return 0
    return 0
}
func PlayerGameInputGameLayer__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}
var jls_021131039156 int64 = 0

