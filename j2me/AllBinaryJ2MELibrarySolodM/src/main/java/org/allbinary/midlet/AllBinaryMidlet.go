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
// jpackage org.allbinary.midlet

// jclass AllBinaryMidlet extends MIDlet implements CommandListener
// jfield AllBinaryMidlet logUtil commonStrings SET_DISPLAY SETTING_ _DISPLAY_ SETTING_NO_TITLE hashtable midletDestroyed
var AllBinaryMidlet__sinit int64 = 0
var AllBinaryMidlet__sv_NULL_ALLBINARY_MIDLET int64 = 0
func AllBinaryMidlet__sget_NULL_ALLBINARY_MIDLET() int64 {
    AllBinaryMidlet__clinit()
    return AllBinaryMidlet__sv_NULL_ALLBINARY_MIDLET
    return 0
}
func AllBinaryMidlet__sset_NULL_ALLBINARY_MIDLET(v int64) int64 {
    AllBinaryMidlet__clinit()
    AllBinaryMidlet__sv_NULL_ALLBINARY_MIDLET = v
    return v
    return 0
}
func AllBinaryMidlet__clinit() int64 {
    if (AllBinaryMidlet__sinit != 0) {
        return 0
    }
    AllBinaryMidlet__sinit = 1
    MIDlet__clinit()
    AllBinaryMidlet__sv_NULL_ALLBINARY_MIDLET = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func AllBinaryMidlet__initFields(this int64) int64 {
    AllBinaryMidlet__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AllBinaryMidlet__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AllBinaryMidlet__uset_SET_DISPLAY(this, jr_literal(&jls_5c241e163c45, "setDisplay"))
    if (jexc != 0) {
        return 0
    }
    AllBinaryMidlet__uset_SETTING_(this, jr_literal(&jls_63b3991fa0e8, "Setting: "))
    if (jexc != 0) {
        return 0
    }
    AllBinaryMidlet__uset__DISPLAY_(this, jr_literal(&jls_4775a46c6cbd, " Display: "))
    if (jexc != 0) {
        return 0
    }
    AllBinaryMidlet__uset_SETTING_NO_TITLE(this, jr_literal(&jls_ad46dfe1fc93, "Setting: No Title, Display: "))
    if (jexc != 0) {
        return 0
    }
    AllBinaryMidlet__uset_hashtable(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AllBinaryMidlet__s_getNullInstance_0() int64 {
    AllBinaryMidlet__clinit()
        if jt(jb(AllBinaryMidlet__sget_NULL_ALLBINARY_MIDLET() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            AllBinaryMidlet__sset_NULL_ALLBINARY_MIDLET(AllBinaryMidlet__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return AllBinaryMidlet__sget_NULL_ALLBINARY_MIDLET()
    return 0
    return 0
}
func AllBinaryMidlet__init_0(this int64) int64 {
    MIDlet__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AllBinaryMidlet__initFields(this)
        jm_putF_3__hSOS(AllBinaryMidlet__uget_logUtil(this), jgetf_CONSTRUCTOR(AllBinaryMidlet__uget_commonStrings(this)), this, jr_literal(&jls_8508fba50bd0, "AllBinaryMidlet::AllBinaryMidlet"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryMidlet__new_0() int64 {
    AllBinaryMidlet__clinit()
    var this int64 = jnew(jcid_AllBinaryMidlet, jsize_AllBinaryMidlet)
    _ = this
    AllBinaryMidlet__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryMidlet__m_setDisplay_1__pO(this int64, p_newDisplay int64) int64 {
    var l_newDisplay int64 = p_newDisplay
    _ = l_newDisplay
        var l_title int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
        _ = l_title
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_newDisplay != NullCanvas__sget_NULL_CANVAS())) {
            l_title = jm_getTitle_0(l_newDisplay)
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(AllBinaryMidlet__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), AllBinaryMidlet__uget_SETTING_(this)), l_title), AllBinaryMidlet__uget__DISPLAY_(this)), jm_toString_1__hO__xDisplayable(StringUtil__s_getInstance_0(), l_newDisplay))), this, AllBinaryMidlet__uget_SET_DISPLAY(this))
            if (jexc != 0) {
    return 0
    }
        }
        var l_display int64 = jm_getDisplay_0(this)
        _ = l_display
        if (jexc != 0) {
    return 0
    }
        jm_setCurrent_1__hO__xDisplayable(l_display, l_newDisplay)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryMidlet__m_getDisplay_0(this int64) int64 {
        return Display__s_getDisplay_1__hO(this)
    return 0
    return 0
}
func AllBinaryMidlet__m_getCurrentDisplayable_0(this int64) int64 {
        return jm_getCurrent_0(Display__s_getDisplay_1__hO(this))
    return 0
    return 0
}
func AllBinaryMidlet__m_setDestroyed_1__pZ(this int64, p_destroyed int64) int64 {
    var l_destroyed int64 = p_destroyed
    _ = l_destroyed
        AllBinaryMidlet__uset_midletDestroyed(this, l_destroyed)
    return 0
    return 0
}
func AllBinaryMidlet__m_isDestroyed_0(this int64) int64 {
        return AllBinaryMidlet__uget_midletDestroyed(this)
    return 0
    return 0
}
func AllBinaryMidlet__m_startApp_0(this int64) int64 {
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryMidlet__m_pauseApp_0(this int64) int64 {
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryMidlet__m_destroyAppInRunnable_2__pZZ(this int64, p_unconditional int64, p_isProgress int64) int64 {
    var l_unconditional int64 = p_unconditional
    _ = l_unconditional
    var l_isProgress int64 = p_isProgress
    _ = l_isProgress
    return 0
    return 0
}
func AllBinaryMidlet__m_destroyApp_1__pZ(this int64, p_unconditional int64) int64 {
    var l_unconditional int64 = p_unconditional
    _ = l_unconditional
        var l_METHOD_NAME int64 = jr_literal(&jls_6cd9d54971be, "AllBinaryMidlet::destroyApp")
        _ = l_METHOD_NAME
        for {
            jm_putF_3__hSOS(AllBinaryMidlet__uget_logUtil(this), jgetf_START(AllBinaryMidlet__uget_commonStrings(this)), this, l_METHOD_NAME)
            if (jexc != 0) {
    break
    }
            PreLogUtil__s_put_3__hSOS(Memory__s_getInfo_0(), this, l_METHOD_NAME)
            if (jexc != 0) {
    break
    }
            jm_setDestroyed_1__hZ(this, 1)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(AllBinaryMidlet__uget_logUtil(this), jgetf_EXCEPTION(AllBinaryMidlet__uget_commonStrings(this)), this, l_METHOD_NAME, l_e)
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
func AllBinaryMidlet__m_setStartStateHashtable_1__pO(this int64, p_hashtable int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
        jm_putF_3__hSOS(AllBinaryMidlet__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_START_LABEL(CommonLabels__s_getInstance_0())), jm_toString_1__hO__xABHashtable(StringUtil__s_getInstance_0(), l_hashtable))), this, jr_literal(&jls_e0f674323d9d, "setStartStateHashtable"))
        if (jexc != 0) {
    return 0
    }
        AllBinaryMidlet__uset_hashtable(this, l_hashtable)
    return 0
    return 0
}
func AllBinaryMidlet__m_getStartStateHashtable_0(this int64) int64 {
        jm_putF_3__hSOS(AllBinaryMidlet__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_START_LABEL(CommonLabels__s_getInstance_0())), jm_toString_1__hO(StringUtil__s_getInstance_0(), AllBinaryMidlet__uget_hashtable(this)))), this, jr_literal(&jls_12056a5a287e, "getStartStateHashtable"))
        if (jexc != 0) {
    return 0
    }
        return AllBinaryMidlet__uget_hashtable(this)
    return 0
    return 0
}
func AllBinaryMidlet__m_getCurrentStateHashtable_0(this int64) int64 {
        jm_putF_3__hSOS(AllBinaryMidlet__uget_logUtil(this), jgetf_START(AllBinaryMidlet__uget_commonStrings(this)), this, jr_literal(&jls_67139a245a4a, "getStateHashtable"))
        if (jexc != 0) {
    return 0
    }
        return jgetf_NULL_TABLE(StdUtil__s_getInstance_0())
    return 0
    return 0
}
func AllBinaryMidlet__m_commandAction_2__pOO(this int64, p_command int64, p_displayable int64) int64 {
    var l_command int64 = p_command
    _ = l_command
    var l_displayable int64 = p_displayable
    _ = l_displayable
    return 0
    return 0
}
var jls_5c241e163c45 int64 = 0
var jls_63b3991fa0e8 int64 = 0
var jls_4775a46c6cbd int64 = 0
var jls_ad46dfe1fc93 int64 = 0
var jls_8508fba50bd0 int64 = 0
var jls_6cd9d54971be int64 = 0
var jls_e0f674323d9d int64 = 0
var jls_12056a5a287e int64 = 0
var jls_67139a245a4a int64 = 0

