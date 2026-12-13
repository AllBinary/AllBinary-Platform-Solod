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
// jpackage org.allbinary.game.configuration

// jclass SaveGameForm extends CommandForm
// jfield SaveGameForm meUtil
var SaveGameForm__sinit int64 = 0
var SaveGameForm__sv_FORM int64 = 0
func SaveGameForm__sget_FORM() int64 {
    SaveGameForm__clinit()
    return SaveGameForm__sv_FORM
    return 0
}
func SaveGameForm__sset_FORM(v int64) int64 {
    SaveGameForm__clinit()
    SaveGameForm__sv_FORM = v
    return v
    return 0
}
func SaveGameForm__clinit() int64 {
    if (SaveGameForm__sinit != 0) {
        return 0
    }
    SaveGameForm__sinit = 1
    CommandForm__clinit()
    SaveGameForm__sv_FORM = CommandForm__s_getNullCommandForm_0()
    return 0
    return 0
}
func SaveGameForm__initFields(this int64) int64 {
    SaveGameForm__uset_meUtil(this, MIDPUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SaveGameForm__s_createForm_4__pOSOO(p_commandListener int64, p_title int64, p_backgrounBasicColor int64, p_foregroundBasicColor int64) int64 {
    SaveGameForm__clinit()
    var l_commandListener int64 = p_commandListener
    _ = l_commandListener
    var l_title int64 = p_title
    _ = l_title
    var l_backgrounBasicColor int64 = p_backgrounBasicColor
    _ = l_backgrounBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        SaveGameForm__sset_FORM(SaveGameForm__new_4(l_commandListener, l_title, l_backgrounBasicColor, l_foregroundBasicColor))
        if (jexc != 0) {
    return 0
    }
        return SaveGameForm__sget_FORM()
    return 0
    return 0
}
func SaveGameForm__s_getInstance_0() int64 {
    SaveGameForm__clinit()
        return SaveGameForm__sget_FORM()
    return 0
    return 0
}
func SaveGameForm__init_4(this int64, p_commandListener int64, p_title int64, p_backgrounBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_commandListener int64 = p_commandListener
    _ = l_commandListener
    var l_title int64 = p_title
    _ = l_title
    var l_backgrounBasicColor int64 = p_backgrounBasicColor
    _ = l_backgrounBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        CommandForm__init_4(this, l_commandListener, l_title, l_backgrounBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        SaveGameForm__initFields(this)
        jm_putF_3__hSOS(SaveGameForm__uget_logUtil(this), jgetf_START(SaveGameForm__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(SaveGameForm__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        var l_timeString int64 = jr_strOfLong(jm_currentTimeMillis_0(ABSystemWrapper__s_getInstance_0()))
        _ = l_timeString
        if (jexc != 0) {
    return 0
    }
        jm_appendItem_2__hOO(SaveGameForm__uget_meUtil(this), this, TextField__new_4(jr_literal(&jls_06c189f44fdc, "Name: "), l_timeString, 30, TextField__sget_ANY()))
        if (jexc != 0) {
    return 0
    }
        jm_initCommands_1__hO__xCommandListener(this, l_commandListener)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SaveGameForm__new_4(p_commandListener int64, p_title int64, p_backgrounBasicColor int64, p_foregroundBasicColor int64) int64 {
    SaveGameForm__clinit()
    var this int64 = jnew(jcid_SaveGameForm, jsize_SaveGameForm)
    _ = this
    SaveGameForm__init_4(this, p_commandListener, p_title, p_backgrounBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SaveGameForm__m_initCommands_1__pO(this int64, p_cmdListener int64) int64 {
    var l_cmdListener int64 = p_cmdListener
    _ = l_cmdListener
        var l_gameCommandsFactory int64 = GameCommandsFactory__s_getInstance_0()
        _ = l_gameCommandsFactory
        if (jexc != 0) {
    return 0
    }
        jm_removeAllCommands_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_addCommand_1__hU(this, jgetf_SAVE(l_gameCommandsFactory))
        if (jexc != 0) {
    return 0
    }
        jm_addCommand_1__hU(this, jgetf_CLOSE_AND_SHOW_GAME_CANVAS(l_gameCommandsFactory))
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
var jls_06c189f44fdc int64 = 0

