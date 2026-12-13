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

// jclass GameDifficultyOptions extends CommandForm
// jfield GameDifficultyOptions meUtil list
var GameDifficultyOptions__sinit int64 = 0
func GameDifficultyOptions__clinit() int64 {
    if (GameDifficultyOptions__sinit != 0) {
        return 0
    }
    GameDifficultyOptions__sinit = 1
    CommandForm__clinit()
    return 0
    return 0
}
func GameDifficultyOptions__initFields(this int64) int64 {
    GameDifficultyOptions__uset_meUtil(this, MIDPUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameDifficultyOptions__init_5(this int64, p_commandListener int64, p_title int64, p_list int64, p_backgrounBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_commandListener int64 = p_commandListener
    _ = l_commandListener
    var l_title int64 = p_title
    _ = l_title
    var l_list int64 = p_list
    _ = l_list
    var l_backgrounBasicColor int64 = p_backgrounBasicColor
    _ = l_backgrounBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        CommandForm__init_4(this, l_commandListener, l_title, l_backgrounBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        GameDifficultyOptions__initFields(this)
        jm_putF_3__hSOS(GameDifficultyOptions__uget_logUtil(this), jgetf_START(GameDifficultyOptions__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(GameDifficultyOptions__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        GameDifficultyOptions__uset_list(this, l_list)
        jm_update_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_initCommands_1__hO__xCommandListener(this, l_commandListener)
        if (jexc != 0) {
    return 0
    }
        var l_gameDifficultyFactory int64 = GameDifficultyFactory__s_getInstance_0()
        _ = l_gameDifficultyFactory
        if (jexc != 0) {
    return 0
    }
        jm_setSelectedId_1__hI(this, jm_getLevel_0(l_gameDifficultyFactory))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameDifficultyOptions__new_5(p_commandListener int64, p_title int64, p_list int64, p_backgrounBasicColor int64, p_foregroundBasicColor int64) int64 {
    GameDifficultyOptions__clinit()
    var this int64 = jnew(jcid_GameDifficultyOptions, jsize_GameDifficultyOptions)
    _ = this
    GameDifficultyOptions__init_5(this, p_commandListener, p_title, p_list, p_backgrounBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameDifficultyOptions__m_open_0(this int64) int64 {
        CommandForm__m_open_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameDifficultyOptions__m_close_0(this int64) int64 {
        CommandForm__m_close_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_save_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameDifficultyOptions__m_save_0(this int64) int64 {
        var l_gameDifficultyFactory int64 = GameDifficultyFactory__s_getInstance_0()
        _ = l_gameDifficultyFactory
        if (jexc != 0) {
    return 0
    }
        jm_setLevel_1__hI(l_gameDifficultyFactory, jm_getSelectedId_0(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameDifficultyOptions__m_initCommands_1__pO(this int64, p_cmdListener int64) int64 {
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
func GameDifficultyOptions__m_update_0(this int64) int64 {
        jm_deleteAll_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_add_3__hOSI(this, GameDifficultyOptions__uget_list(this), jr_literal(&jls_417287e928ca, "Difficulty"), Choice__sget_EXCLUSIVE())
        if (jexc != 0) {
    return 0
    }
        CommandForm__m_update_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameDifficultyOptions__m_add_3__pOSI(this int64, p_list int64, p_name int64, p_option int64) int64 {
    var l_list int64 = p_list
    _ = l_list
    var l_name int64 = p_name
    _ = l_name
    var l_option int64 = p_option
    _ = l_option
        var l_choiceGroup int64 = jm_getChoiceGroup_3__hOSI__xBasicArrayList_String_int(this, l_list, l_name, l_option)
        _ = l_choiceGroup
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_size_0(l_list) > 0)) {
            jm_setSelectedIndex_2__hIZ(l_choiceGroup, 0, 1)
            if (jexc != 0) {
    return 0
    }
        }
        jm_appendItem_2__hOO(GameDifficultyOptions__uget_meUtil(this), this, l_choiceGroup)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameDifficultyOptions__m_getChoiceGroup_3__pOSI(this int64, p_list int64, p_name int64, p_option int64) int64 {
    var l_list int64 = p_list
    _ = l_list
    var l_name int64 = p_name
    _ = l_name
    var l_option int64 = p_option
    _ = l_option
        var l_METHOD_NAME int64 = jr_literal(&jls_b8afb8272cb8, "addChoiceGroup")
        _ = l_METHOD_NAME
        var l_NAME int64 = jr_literal(&jls_c7b6f63d43bc, "Adding Choice: ")
        _ = l_NAME
        var l_choiceGroup int64 = ChoiceGroup__new_4(l_name, l_option, jm_getArrayInstance_0(StringUtil__s_getInstance_0()), NullImage__sget_NULL_IMAGE_ARRAY())
        _ = l_choiceGroup
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_anyType int64 = 0
        _ = l_anyType
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N80178 bool = true
_ = jfirst_N80178
            for {
                if (!jfirst_N80178) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N80178 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_anyType = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            jm_putF_3__hSOS(GameDifficultyOptions__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), l_NAME), jm_toString_0(l_anyType))), this, l_METHOD_NAME)
            if (jexc != 0) {
    break
    }
            jm_append_2__hSU(l_choiceGroup, jm_toString_0(l_anyType), NullImage__sget_NULL_IMAGE())
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_choiceGroup
    return 0
    return 0
}
func GameDifficultyOptions__m_setSelectedId_1__pI(this int64, p_id int64) int64 {
    var l_id int64 = p_id
    _ = l_id
        var l_choiceGroup int64 = jm_get_1__hI(this, 0)
        _ = l_choiceGroup
        if (jexc != 0) {
    return 0
    }
        jm_setSelectedIndex_2__hIZ(l_choiceGroup, l_id, 1)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameDifficultyOptions__m_getSelectedId_0(this int64) int64 {
        var l_choiceGroup int64 = jm_get_1__hI(this, 0)
        _ = l_choiceGroup
        if (jexc != 0) {
    return 0
    }
        return jm_getSelectedIndex_0(l_choiceGroup)
    return 0
    return 0
}
func GameDifficultyOptions__m_getSelectedText_0(this int64) int64 {
        var l_choiceGroup int64 = jm_get_1__hI(this, 0)
        _ = l_choiceGroup
        if (jexc != 0) {
    return 0
    }
        var l_value int64 = jm_intValue_0(Integer__s_valueOfString_1(jm_getString_1__hI(l_choiceGroup, jm_getSelectedIndex_0(l_choiceGroup))))
        _ = l_value
        if (jexc != 0) {
    return 0
    }
        return l_value
    return 0
    return 0
}
var jls_417287e928ca int64 = 0
var jls_b8afb8272cb8 int64 = 0
var jls_c7b6f63d43bc int64 = 0

