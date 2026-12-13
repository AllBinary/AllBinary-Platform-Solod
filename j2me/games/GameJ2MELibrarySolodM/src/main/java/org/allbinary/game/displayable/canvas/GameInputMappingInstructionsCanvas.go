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
// jpackage org.allbinary.game.displayable.canvas

// jclass GameInputMappingInstructionsCanvas extends GameCommandCanvas
// jfield GameInputMappingInstructionsCanvas drawStringUtil TITLE instructions colorFillPaintable anchor
var GameInputMappingInstructionsCanvas__sinit int64 = 0
var GameInputMappingInstructionsCanvas__sv_DISPLAY int64 = 0
func GameInputMappingInstructionsCanvas__sget_DISPLAY() int64 {
    GameInputMappingInstructionsCanvas__clinit()
    return GameInputMappingInstructionsCanvas__sv_DISPLAY
    return 0
}
func GameInputMappingInstructionsCanvas__sset_DISPLAY(v int64) int64 {
    GameInputMappingInstructionsCanvas__clinit()
    GameInputMappingInstructionsCanvas__sv_DISPLAY = v
    return v
    return 0
}
var GameInputMappingInstructionsCanvas__sv_CLOSE int64 = 0
func GameInputMappingInstructionsCanvas__sget_CLOSE() int64 {
    GameInputMappingInstructionsCanvas__clinit()
    return GameInputMappingInstructionsCanvas__sv_CLOSE
    return 0
}
func GameInputMappingInstructionsCanvas__sset_CLOSE(v int64) int64 {
    GameInputMappingInstructionsCanvas__clinit()
    GameInputMappingInstructionsCanvas__sv_CLOSE = v
    return v
    return 0
}
var GameInputMappingInstructionsCanvas__sv_NAME int64 = 0
func GameInputMappingInstructionsCanvas__sget_NAME() int64 {
    GameInputMappingInstructionsCanvas__clinit()
    return GameInputMappingInstructionsCanvas__sv_NAME
    return 0
}
func GameInputMappingInstructionsCanvas__sset_NAME(v int64) int64 {
    GameInputMappingInstructionsCanvas__clinit()
    GameInputMappingInstructionsCanvas__sv_NAME = v
    return v
    return 0
}
func GameInputMappingInstructionsCanvas__clinit() int64 {
    if (GameInputMappingInstructionsCanvas__sinit != 0) {
        return 0
    }
    GameInputMappingInstructionsCanvas__sinit = 1
    GameCommandCanvas__clinit()
    GameInputMappingInstructionsCanvas__sv_DISPLAY = Command__new_4(jr_literal(&jls_8c38e8325e3e, "Help"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1)
    GameInputMappingInstructionsCanvas__sv_CLOSE = Command__new_4(jr_literal(&jls_2d87d1f71bab, "Close"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1)
    GameInputMappingInstructionsCanvas__sv_NAME = jr_literal(&jls_0ba332b3c3a0, "GameInputMappingInstructionsCanvas")
    return 0
    return 0
}
func GameInputMappingInstructionsCanvas__initFields(this int64) int64 {
    GameInputMappingInstructionsCanvas__uset_drawStringUtil(this, DrawStringUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameInputMappingInstructionsCanvas__uset_TITLE(this, jr_literal(&jls_c5363fd3b197, "Input Instructions"))
    if (jexc != 0) {
        return 0
    }
    GameInputMappingInstructionsCanvas__uset_instructions(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(15), 0, jr_literal(&jls_f4b94333a217, "Add Input Mapping:")), 1, jr_literal(&jls_e73989745078, "1. Select the desired action by generating a currently defined input for a given action.")), 2, jr_literal(&jls_717f7a97efd8, "(Example: Press the '1' key to select the Fire action)")), 3, jr_literal(&jls_25e7b773e35a, "2. Make the newly desired input for the selected action.")), 4, jr_literal(&jls_2c2f26a44af8, "(Example: Press 'f' to add it to the selected action)")), 5, jr_literal(&jls_b81434cebb8d, "Note: If the input is already mapped to another action then it will not be added. You")), 6, jr_literal(&jls_aba1f6292754, "will need to deleted from the other action before adding it to another.")), 7, jr_literal(&jls_33dc43630d6e, "Warning: Not all keys map for a given platform and show as Unknown.")), 8, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())), 9, jr_literal(&jls_8ed56291110c, "Remove Input Mapping:")), 10, jr_literal(&jls_e73989745078, "1. Select the desired action by generating a currently defined input for a given action.")), 11, jr_literal(&jls_547d718c85b1, "(Example: Press the key '1' to select the Fire action)")), 12, jr_literal(&jls_c35a0ca72420, "2. Select a mapped input for the selected action.")), 13, jr_literal(&jls_cc089388a8b0, "(Example: Press the key '1' to select the '1' key input for the selected Fire action)")), 14, jr_literal(&jls_5f6a646105f6, "3. Press the Delete Key.")))
    if (jexc != 0) {
        return 0
    }
    GameInputMappingInstructionsCanvas__uset_anchor(this, Anchor__sget_TOP_LEFT())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameInputMappingInstructionsCanvas__init_2(this int64, p_commandListener int64, p_allBinaryGameLayerManager int64) int64 {
    var l_commandListener int64 = p_commandListener
    _ = l_commandListener
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
        GameCommandCanvas__init_4(this, l_commandListener, GameInputMappingInstructionsCanvas__sget_NAME(), jm_getBackgroundBasicColor_0(l_allBinaryGameLayerManager), jm_getForegroundBasicColor_0(l_allBinaryGameLayerManager))
        if (jexc != 0) {
    return 0
    }
        GameInputMappingInstructionsCanvas__initFields(this)
        jm_putF_3__hSOS(GameInputMappingInstructionsCanvas__uget_logUtil(this), jgetf_START(GameInputMappingInstructionsCanvas__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(GameInputMappingInstructionsCanvas__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        GameInputMappingInstructionsCanvas__uset_colorFillPaintable(this, jm_getInstance_2__hUZ(ColorFillPaintableFactory__s_getInstance_0(), jm_getBackgroundBasicColor_0(l_allBinaryGameLayerManager), 0))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingInstructionsCanvas__new_2(p_commandListener int64, p_allBinaryGameLayerManager int64) int64 {
    GameInputMappingInstructionsCanvas__clinit()
    var this int64 = jnew(jcid_GameInputMappingInstructionsCanvas, jsize_GameInputMappingInstructionsCanvas)
    _ = this
    GameInputMappingInstructionsCanvas__init_2(this, p_commandListener, p_allBinaryGameLayerManager)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInputMappingInstructionsCanvas__m_initCommands_1__pO(this int64, p_cmdListener int64) int64 {
    var l_cmdListener int64 = p_cmdListener
    _ = l_cmdListener
        jm_removeAllCommands_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_addCommand_1__hO(this, GameInputMappingInstructionsCanvas__sget_CLOSE())
        if (jexc != 0) {
    return 0
    }
        jm_setCommandListener_1__hO__xCommandListener(this, l_cmdListener)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingInstructionsCanvas__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_process_1__hO__xGraphics(GameInputMappingInstructionsCanvas__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(GameInputMappingInstructionsCanvas__uget_colorFillPaintable(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        var l_halfWidth int64 = jm_getLastHalfWidth_0(GameInputMappingInstructionsCanvas__uget_displayInfo(this))
        _ = l_halfWidth
        if (jexc != 0) {
    return 0
    }
        var l_beginWidth int64 = (jishr(jm_stringWidth_1__hS(jm_getFont_0(l_graphics), GameInputMappingInstructionsCanvas__uget_TITLE(this)), 1))
        _ = l_beginWidth
        if (jexc != 0) {
    return 0
    }
        jm_setColor_1__hU(l_graphics, GameInputMappingInstructionsCanvas__uget_foregroundColor(this))
        if (jexc != 0) {
    return 0
    }
        jm_drawString_4__hSIUI(l_graphics, GameInputMappingInstructionsCanvas__uget_TITLE(this), ji(l_halfWidth - l_beginWidth), GameInputMappingInstructionsCanvas__uget_fontHeight(this), GameInputMappingInstructionsCanvas__uget_anchor(this))
        if (jexc != 0) {
    return 0
    }
        jm_drawCenterStrings_6__hOAIUIU(GameInputMappingInstructionsCanvas__uget_drawStringUtil(this), l_graphics, GameInputMappingInstructionsCanvas__uget_instructions(this), jm_getLastWidth_0(GameInputMappingInstructionsCanvas__uget_displayInfo(this)), GameInputMappingInstructionsCanvas__uget_fontHeight(this), l_halfWidth, ji(3 * GameInputMappingInstructionsCanvas__uget_fontHeight(this)))
        if (jexc != 0) {
    return 0
    }
        GameCommandCanvas__m_paint_1__hO__xGraphics(this, l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_8c38e8325e3e int64 = 0
var jls_2d87d1f71bab int64 = 0
var jls_0ba332b3c3a0 int64 = 0
var jls_c5363fd3b197 int64 = 0
var jls_f4b94333a217 int64 = 0
var jls_e73989745078 int64 = 0
var jls_717f7a97efd8 int64 = 0
var jls_25e7b773e35a int64 = 0
var jls_2c2f26a44af8 int64 = 0
var jls_b81434cebb8d int64 = 0
var jls_aba1f6292754 int64 = 0
var jls_33dc43630d6e int64 = 0
var jls_8ed56291110c int64 = 0
var jls_547d718c85b1 int64 = 0
var jls_c35a0ca72420 int64 = 0
var jls_cc089388a8b0 int64 = 0
var jls_5f6a646105f6 int64 = 0

