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

// jclass GameInputMappingCanvas extends GameCommandCanvas implements InputMappingInterface
// jfield GameInputMappingCanvas paintable helpPaintable colorFillPaintable inputMapping NONE abeClientInformation selectedGameKey selectedInput inputFactory
var GameInputMappingCanvas__sinit int64 = 0
var GameInputMappingCanvas__sv_NAME int64 = 0
func GameInputMappingCanvas__sget_NAME() int64 {
    GameInputMappingCanvas__clinit()
    return GameInputMappingCanvas__sv_NAME
    return 0
}
func GameInputMappingCanvas__sset_NAME(v int64) int64 {
    GameInputMappingCanvas__clinit()
    GameInputMappingCanvas__sv_NAME = v
    return v
    return 0
}
var GameInputMappingCanvas__sv_DISPLAY int64 = 0
func GameInputMappingCanvas__sget_DISPLAY() int64 {
    GameInputMappingCanvas__clinit()
    return GameInputMappingCanvas__sv_DISPLAY
    return 0
}
func GameInputMappingCanvas__sset_DISPLAY(v int64) int64 {
    GameInputMappingCanvas__clinit()
    GameInputMappingCanvas__sv_DISPLAY = v
    return v
    return 0
}
var GameInputMappingCanvas__sv_DEFAULT int64 = 0
func GameInputMappingCanvas__sget_DEFAULT() int64 {
    GameInputMappingCanvas__clinit()
    return GameInputMappingCanvas__sv_DEFAULT
    return 0
}
func GameInputMappingCanvas__sset_DEFAULT(v int64) int64 {
    GameInputMappingCanvas__clinit()
    GameInputMappingCanvas__sv_DEFAULT = v
    return v
    return 0
}
func GameInputMappingCanvas__clinit() int64 {
    if (GameInputMappingCanvas__sinit != 0) {
        return 0
    }
    GameInputMappingCanvas__sinit = 1
    GameCommandCanvas__clinit()
    GameInputMappingCanvas__sv_NAME = jr_literal(&jls_4f169ffc219e, "GameInputMappingCanvas")
    GameInputMappingCanvas__sv_DISPLAY = Command__new_4(jr_literal(&jls_4b877b6a6777, "Controls"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 2)
    GameInputMappingCanvas__sv_DEFAULT = Command__new_4(jr_literal(&jls_80bfe8b5b0c5, "Default"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 2)
    return 0
    return 0
}
func GameInputMappingCanvas__initFields(this int64) int64 {
    GameInputMappingCanvas__uset_NONE(this, jgetf_NONE(GameKeyFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    GameInputMappingCanvas__uset_selectedGameKey(this, GameInputMappingCanvas__uget_NONE(this))
    if (jexc != 0) {
        return 0
    }
    GameInputMappingCanvas__uset_selectedInput(this, GameInputMappingCanvas__uget_NONE(this))
    if (jexc != 0) {
        return 0
    }
    GameInputMappingCanvas__uset_inputFactory(this, InputFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameInputMappingCanvas__init_4(this int64, p_abeClientInformation int64, p_commandListener int64, p_allBinaryGameLayerManager int64, p_helpPaintable int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_commandListener int64 = p_commandListener
    _ = l_commandListener
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
    var l_helpPaintable int64 = p_helpPaintable
    _ = l_helpPaintable
        GameCommandCanvas__init_4(this, l_commandListener, GameInputMappingCanvas__sget_NAME(), jm_getBackgroundBasicColor_0(l_allBinaryGameLayerManager), jm_getForegroundBasicColor_0(l_allBinaryGameLayerManager))
        if (jexc != 0) {
    return 0
    }
        GameInputMappingCanvas__initFields(this)
        jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jgetf_START(GameInputMappingCanvas__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(GameInputMappingCanvas__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_helpPaintable == 0)) {
            jthrow(Exception__new_1(jr_literal(&jls_6b90c4cb341f, "Help Paintable Exception")))
            if (jexc != 0) {
    return 0
    }
        }
        GameInputMappingCanvas__uset_abeClientInformation(this, l_abeClientInformation)
        GameInputMappingCanvas__uset_helpPaintable(this, l_helpPaintable)
        GameInputMappingCanvas__uset_inputMapping(this, jm_getPersistentInputMappingInstance_0(PlatformInputMappingFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        GameInputMappingCanvas__uset_paintable(this, ProcessPaintable__new_0())
        if (jexc != 0) {
    return 0
    }
        GameInputMappingCanvas__uset_colorFillPaintable(this, jm_getInstance_2__hUZ(ColorFillPaintableFactory__s_getInstance_0(), jm_getBackgroundBasicColor_0(l_allBinaryGameLayerManager), 0))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingCanvas__new_4(p_abeClientInformation int64, p_commandListener int64, p_allBinaryGameLayerManager int64, p_helpPaintable int64) int64 {
    GameInputMappingCanvas__clinit()
    var this int64 = jnew(jcid_GameInputMappingCanvas, jsize_GameInputMappingCanvas)
    _ = this
    GameInputMappingCanvas__init_4(this, p_abeClientInformation, p_commandListener, p_allBinaryGameLayerManager, p_helpPaintable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInputMappingCanvas__m_close_0(this int64) int64 {
        GameCommandCanvas__m_close_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_process_0(GameInputMappingCanvas__uget_paintable(this))
        if (jexc != 0) {
    return 0
    }
        GameInputMappingCanvas__uset_selectedGameKey(this, GameInputMappingCanvas__uget_NONE(this))
        GameInputMappingCanvas__uset_selectedInput(this, GameInputMappingCanvas__uget_NONE(this))
        jm_update_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingCanvas__m_initCommands_1__pO(this int64, p_cmdListener int64) int64 {
    var l_cmdListener int64 = p_cmdListener
    _ = l_cmdListener
        jm_removeAllCommands_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_addCommand_1__hU(this, jgetf_CLOSE_AND_SHOW_GAME_CANVAS(GameCommandsFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_addCommand_1__hO(this, GameInputMappingCanvas__sget_DEFAULT())
        if (jexc != 0) {
    return 0
    }
        jm_addCommand_1__hU(this, GameInputMappingInstructionsCanvas__sget_DISPLAY())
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
func GameInputMappingCanvas__m_keyPressed_1__pI(this int64, p_keyCode int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
        jm_keyPressedByDevice_2__hII(this, l_keyCode, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingCanvas__m_keyReleased_1__pI(this int64, p_keyCode int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
        jm_keyReleasedByDevice_2__hII(this, l_keyCode, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingCanvas__m_keyRepeated_1__pI(this int64, p_keyCode int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
        jm_keyRepeatedByDevice_2__hII(this, l_keyCode, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingCanvas__m_keyPressedByDevice_2__pII(this int64, p_keyCode int64, p_deviceId int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
        jm_addGameKey_2__hIZ(this, l_keyCode, 0)
        if (jexc != 0) {
    return 0
    }
        GameCommandCanvas__m_keyPressedByDevice_2__hII(this, l_keyCode, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingCanvas__m_addGameKey_2__pIZ(this int64, p_keyCode int64, p_repeated int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_repeated int64 = p_repeated
    _ = l_repeated
        for {
            jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_b36ec7d1587b, "Raw Device Key Code: ")), Integer__s_toHexString_1__hI(l_keyCode))), this, jgetf_ADD_KEY_EVENT(GameInputMappingCanvas__uget_gameInputStrings(this)))
            if (jexc != 0) {
    break
    }
            var l_gameKey int64 = jm_getInstanceForCanvas_2__hOI(GameInputMappingCanvas__uget_inputToGameKeyMapping(this), this, l_keyCode)
            _ = l_gameKey
            if (jexc != 0) {
    break
    }
            var l_input int64 = jm_getInstanceById_1__hI(GameInputMappingCanvas__uget_inputFactory(this), l_keyCode)
            _ = l_input
            if (jexc != 0) {
    break
    }
            jm_processInputMapping_2__hOO__xGameKey_Input(this, l_gameKey, l_input)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(GameInputMappingCanvas__uget_logUtil(this), jr_literal(&jls_a95c1957faa7, "Key Event Error"), this, jgetf_ADD_KEY_EVENT(GameInputMappingCanvas__uget_gameInputStrings(this)), l_e)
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
func GameInputMappingCanvas__m_processInputMapping_2__pOO(this int64, p_gameKey int64, p_input int64) int64 {
    var l_gameKey int64 = p_gameKey
    _ = l_gameKey
    var l_input int64 = p_input
    _ = l_input
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_df2bd9a48e46, "Start Passed GameKey: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xGameKey(GameInputMappingCanvas__uget_stringUtil(this), l_gameKey))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bbd4c7ce9213, " Input: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xInput(GameInputMappingCanvas__uget_stringUtil(this), l_input))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_PROCESS(GameInputMappingCanvas__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(GameInputMappingCanvas__uget_selectedGameKey(this) != GameInputMappingCanvas__uget_NONE(this))) {
            jm_gameActionCrud_2__hOO__xGameKey_Input(this, l_gameKey, l_input)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_setSelectedAction_1__hO__xGameKey(this, l_gameKey)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GameInputMappingCanvas__m_setSelectedAction_1__pO(this int64, p_gameKey int64) int64 {
    var l_gameKey int64 = p_gameKey
    _ = l_gameKey
        jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_598134f3710e, "Selected GameKey: ")), jm_toString_1__hO__xGameKey(GameInputMappingCanvas__uget_stringUtil(this), l_gameKey))), this, jr_literal(&jls_d3418ae2bbbc, "setSelectedAction"))
        if (jexc != 0) {
    return 0
    }
        GameInputMappingCanvas__uset_selectedGameKey(this, l_gameKey)
        GameInputMappingCanvas__uset_selectedInput(this, GameInputMappingCanvas__uget_NONE(this))
        jm_update_2__hOO(GameInputMappingCanvas__uget_helpPaintable(this), GameInputMappingCanvas__uget_selectedGameKey(this), GameInputMappingCanvas__uget_selectedInput(this))
        if (jexc != 0) {
    return 0
    }
        jm_onChangeRepaint_1__hO(GameInputMappingCanvas__uget_repaintBehavior(this), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingCanvas__m_gameActionCrud_2__pOO(this int64, p_gameKey int64, p_input int64) int64 {
    var l_gameKey int64 = p_gameKey
    _ = l_gameKey
    var l_input int64 = p_input
    _ = l_input
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_58656f33f455, "Start GameKey: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(GameInputMappingCanvas__uget_stringUtil(this), GameInputMappingCanvas__uget_selectedGameKey(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bbd4c7ce9213, " Input: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(GameInputMappingCanvas__uget_stringUtil(this), GameInputMappingCanvas__uget_selectedInput(this)))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_b28f9ffe5265, "gameActionCrud"))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(GameInputMappingCanvas__uget_selectedInput(this) == GameInputMappingCanvas__uget_NONE(this))) {
            var l_list int64 = jm_getMappedInput_1__hO(jm_getInputMapping_0(GameInputMappingCanvas__uget_inputMapping(this)), GameInputMappingCanvas__uget_selectedGameKey(this))
            _ = l_list
            if (jexc != 0) {
    return 0
    }
            var l_isInputAlreadyMappedToSelectedAction int64 = jm_contains_1__hO__xInput(l_list, l_input)
            _ = l_isInputAlreadyMappedToSelectedAction
            if (jexc != 0) {
    return 0
    }
            if jt(l_isInputAlreadyMappedToSelectedAction) {
                jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_ad044c59c1e8, "Already Mapped Input: ")), jm_toString_1__hO__xInput(GameInputMappingCanvas__uget_stringUtil(this), l_input))), this, jr_literal(&jls_b28f9ffe5265, "gameActionCrud"))
                if (jexc != 0) {
    return 0
    }
                GameInputMappingCanvas__uset_selectedInput(this, l_input)
                jm_update_2__hOO(GameInputMappingCanvas__uget_helpPaintable(this), GameInputMappingCanvas__uget_selectedGameKey(this), GameInputMappingCanvas__uget_selectedInput(this))
                if (jexc != 0) {
    return 0
    }
                jm_onChangeRepaint_1__hO(GameInputMappingCanvas__uget_repaintBehavior(this), this)
                if (jexc != 0) {
    return 0
    }
            } else {
                jm_addNewMapping_2__hOO__xGameKey_Input(this, l_gameKey, l_input)
                if (jexc != 0) {
    return 0
    }
            }
        } else if jt(jm_isDelete_1__hO__xInput(GameInputMappingCanvas__uget_inputMapping(this), l_input)) {
            jm_deleteCurrentMapping_0(this)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_setSelectedAction_1__hO__xGameKey(this, l_gameKey)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GameInputMappingCanvas__m_addNewMapping_2__pOO(this int64, p_gameKey int64, p_input int64) int64 {
    var l_gameKey int64 = p_gameKey
    _ = l_gameKey
    var l_input int64 = p_input
    _ = l_input
        var l_METHOD_NAME int64 = jr_literal(&jls_460868285596, "addNewMapping")
        _ = l_METHOD_NAME
        jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jgetf_START(GameInputMappingCanvas__uget_commonStrings(this)), this, l_METHOD_NAME)
        if (jexc != 0) {
    return 0
    }
        var l_isInputAlreadyMapped int64 = jm_isMapped_1__hO__xInput(jm_getInputMapping_0(GameInputMappingCanvas__uget_inputMapping(this)), l_input)
        _ = l_isInputAlreadyMapped
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jnot(l_isInputAlreadyMapped)) && jt(jnot(jm_isSystemInput_1__hO__xInput(GameInputMappingCanvas__uget_inputMapping(this), l_input))))) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5ea660c2ef55, "Add Key Mapping : GameKey: "))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(GameInputMappingCanvas__uget_stringUtil(this), GameInputMappingCanvas__uget_selectedGameKey(this)))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bbd4c7ce9213, " Input: "))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(GameInputMappingCanvas__uget_stringUtil(this), GameInputMappingCanvas__uget_selectedInput(this)))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, l_METHOD_NAME)
            if (jexc != 0) {
    return 0
    }
            jm_add_2__hOO(jm_getInputMapping_0(GameInputMappingCanvas__uget_inputMapping(this)), GameInputMappingCanvas__uget_selectedGameKey(this), l_input)
            if (jexc != 0) {
    return 0
    }
            GameInputMappingCanvas__uset_selectedInput(this, l_input)
            jm_update_0(this)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jr_literal(&jls_c843d434b93c, "Unable to add Mapping since one already exists or is MENU, HOME, or BACK key and setting selected action to what it is already mapped to"), this, l_METHOD_NAME)
            if (jexc != 0) {
    return 0
    }
            jm_setSelectedAction_1__hO__xGameKey(this, l_gameKey)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GameInputMappingCanvas__m_deleteCurrentMapping_0(this int64) int64 {
        var l_METHOD_NAME int64 = jr_literal(&jls_d2c71e7b8695, "deleteCurrentMapping")
        _ = l_METHOD_NAME
        var l_list int64 = jm_getMappedInput_1__hO(jm_getInputMapping_0(GameInputMappingCanvas__uget_inputMapping(this)), GameInputMappingCanvas__uget_selectedGameKey(this))
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_size_0(l_list) > 1)) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_58656f33f455, "Start GameKey: "))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5aaaac5318f1, "Remove Key Mapping: GameKey: "))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(GameInputMappingCanvas__uget_stringUtil(this), GameInputMappingCanvas__uget_selectedGameKey(this)))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bbd4c7ce9213, " Input: "))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(GameInputMappingCanvas__uget_stringUtil(this), GameInputMappingCanvas__uget_selectedInput(this)))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, l_METHOD_NAME)
            if (jexc != 0) {
    return 0
    }
            jm_remove_2__hOO(jm_getInputMapping_0(GameInputMappingCanvas__uget_inputMapping(this)), GameInputMappingCanvas__uget_selectedGameKey(this), GameInputMappingCanvas__uget_selectedInput(this))
            if (jexc != 0) {
    return 0
    }
            GameInputMappingCanvas__uset_selectedInput(this, GameInputMappingCanvas__uget_NONE(this))
            jm_update_0(this)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_putF_3__hSOS(GameInputMappingCanvas__uget_logUtil(this), jr_literal(&jls_a16aede0b14d, "Can't Remove Last Key Mapping"), this, l_METHOD_NAME)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GameInputMappingCanvas__m_setDefault_0(this int64) int64 {
        jm_setDefault_1__hO(GameInputMappingCanvas__uget_inputMapping(this), GameInputMappingCanvas__uget_abeClientInformation(this))
        if (jexc != 0) {
    return 0
    }
        jm_update_2__hOO(GameInputMappingCanvas__uget_helpPaintable(this), GameInputMappingCanvas__uget_NONE(this), GameInputMappingCanvas__uget_NONE(this))
        if (jexc != 0) {
    return 0
    }
        jm_onChangeRepaint_1__hO(GameInputMappingCanvas__uget_repaintBehavior(this), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingCanvas__m_update_0(this int64) int64 {
        jm_update_1__hO(GameInputMappingCanvas__uget_inputMapping(this), GameInputMappingCanvas__uget_abeClientInformation(this))
        if (jexc != 0) {
    return 0
    }
        jm_update_2__hOO(GameInputMappingCanvas__uget_helpPaintable(this), GameInputMappingCanvas__uget_selectedGameKey(this), GameInputMappingCanvas__uget_selectedInput(this))
        if (jexc != 0) {
    return 0
    }
        jm_onChangeRepaint_1__hO(GameInputMappingCanvas__uget_repaintBehavior(this), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMappingCanvas__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_paint_1__hO__xGraphics(GameInputMappingCanvas__uget_colorFillPaintable(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(GameInputMappingCanvas__uget_helpPaintable(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(GameInputMappingCanvas__uget_paintable(this), l_graphics)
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
var jls_4f169ffc219e int64 = 0
var jls_4b877b6a6777 int64 = 0
var jls_80bfe8b5b0c5 int64 = 0
var jls_6b90c4cb341f int64 = 0
var jls_b36ec7d1587b int64 = 0
var jls_a95c1957faa7 int64 = 0
var jls_df2bd9a48e46 int64 = 0
var jls_bbd4c7ce9213 int64 = 0
var jls_598134f3710e int64 = 0
var jls_d3418ae2bbbc int64 = 0
var jls_58656f33f455 int64 = 0
var jls_b28f9ffe5265 int64 = 0
var jls_ad044c59c1e8 int64 = 0
var jls_460868285596 int64 = 0
var jls_5ea660c2ef55 int64 = 0
var jls_c843d434b93c int64 = 0
var jls_d2c71e7b8695 int64 = 0
var jls_5aaaac5318f1 int64 = 0
var jls_a16aede0b14d int64 = 0

