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
// jpackage org.allbinary.graphics.opengles

// jclass CurrentDisplayableFactory extends Object
// jfield CurrentDisplayableFactory commonStrings canvasStrings stringUtil SET_DISPLAYABLE SET_RUNNABLE CLEAR_RUNNABLE SET_USED_RUNNABLE RUNNABLE RUNNABLE_WAS_ALREADY_IN_USE DEFAULT_CHILD_NAME_LIST displayable openGlReadydisplayable runnable usedRunnable
var CurrentDisplayableFactory__sinit int64 = 0
var CurrentDisplayableFactory__sv_instance int64 = 0
func CurrentDisplayableFactory__sget_instance() int64 {
    CurrentDisplayableFactory__clinit()
    return CurrentDisplayableFactory__sv_instance
    return 0
}
func CurrentDisplayableFactory__sset_instance(v int64) int64 {
    CurrentDisplayableFactory__clinit()
    CurrentDisplayableFactory__sv_instance = v
    return v
    return 0
}
func CurrentDisplayableFactory__clinit() int64 {
    if (CurrentDisplayableFactory__sinit != 0) {
        return 0
    }
    CurrentDisplayableFactory__sinit = 1
    Object__clinit()
    CurrentDisplayableFactory__sv_instance = CurrentDisplayableFactory__new_0()
    return 0
    return 0
}
func CurrentDisplayableFactory__initFields(this int64) int64 {
    CurrentDisplayableFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_canvasStrings(this, CanvasStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_stringUtil(this, StringUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_SET_DISPLAYABLE(this, jr_literal(&jls_c5b4860b7be1, "setDisplayable"))
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_SET_RUNNABLE(this, jr_literal(&jls_228a820c29dd, "setRunnable"))
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_CLEAR_RUNNABLE(this, jr_literal(&jls_9635f1c43134, "clearRunnable"))
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_SET_USED_RUNNABLE(this, jr_literal(&jls_905cf1a92c90, "setUsedRunnable"))
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_RUNNABLE(this, jr_literal(&jls_3530c03f4a7f, "Runnable: "))
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_RUNNABLE_WAS_ALREADY_IN_USE(this, jr_literal(&jls_f51971fd3f2f, "Runnable was already in use: "))
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_DEFAULT_CHILD_NAME_LIST(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_displayable(this, NullDisplayable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_openGlReadydisplayable(this, NullDisplayable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_runnable(this, NullWaitGameRunnable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__uset_usedRunnable(this, NullWaitGameRunnable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CurrentDisplayableFactory__s_getInstance_0() int64 {
    CurrentDisplayableFactory__clinit()
        return CurrentDisplayableFactory__sget_instance()
    return 0
    return 0
}
func CurrentDisplayableFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CurrentDisplayableFactory__initFields(this)
        jm_add_1__hS(CurrentDisplayableFactory__uget_DEFAULT_CHILD_NAME_LIST(this), jgetf_ABOUT(CurrentDisplayableFactory__uget_canvasStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hS(CurrentDisplayableFactory__uget_DEFAULT_CHILD_NAME_LIST(this), jgetf_OPTIONS(CurrentDisplayableFactory__uget_canvasStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hS(CurrentDisplayableFactory__uget_DEFAULT_CHILD_NAME_LIST(this), GameInputMappingCanvas__sget_NAME())
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hS(CurrentDisplayableFactory__uget_DEFAULT_CHILD_NAME_LIST(this), GameInputMappingInstructionsCanvas__sget_NAME())
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hS(CurrentDisplayableFactory__uget_DEFAULT_CHILD_NAME_LIST(this), HighScoresCanvas__sget_NAME())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentDisplayableFactory__new_0() int64 {
    CurrentDisplayableFactory__clinit()
    var this int64 = jnew(jcid_CurrentDisplayableFactory, jsize_CurrentDisplayableFactory)
    _ = this
    CurrentDisplayableFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CurrentDisplayableFactory__m_setMyCanvas_1__pO(this int64, p_displayable int64) int64 {
    var l_displayable int64 = p_displayable
    _ = l_displayable
        if jt(jb(jisa(jclass(CurrentDisplayableFactory__uget_displayable(this)), jcid_MyCanvas))) {
            if jt(jm_hasChild_1__hO__xMyCanvas(l_displayable, CurrentDisplayableFactory__uget_displayable(this))) {
                PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_d1ba7b1c9441, "Child Displayable is already set for: ")), jm_toString_1__hO__xMyCanvas(CurrentDisplayableFactory__uget_stringUtil(this), l_displayable))), this, CurrentDisplayableFactory__uget_SET_DISPLAYABLE(this))
                if (jexc != 0) {
    return 0
    }
                return 0
            }
        }
        jm_setDisplayable_1__hO__xMyCanvas(this, l_displayable)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentDisplayableFactory__m_setDisplayable_1__pO(this int64, p_displayable int64) int64 {
    var l_displayable int64 = p_displayable
    _ = l_displayable
        CurrentDisplayableFactory__uset_displayable(this, l_displayable)
        jm_setOpenGlReadydisplayable_1__hO__xDisplayable(this, l_displayable)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentDisplayableFactory__m_setOpenGlReadydisplayable_1__pO(this int64, p_openGlReadydisplayable int64) int64 {
    var l_openGlReadydisplayable int64 = p_openGlReadydisplayable
    _ = l_openGlReadydisplayable
        CurrentDisplayableFactory__uset_openGlReadydisplayable(this, l_openGlReadydisplayable)
        jm_update_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentDisplayableFactory__m_getOpenGlReadydisplayable_0(this int64) int64 {
        return CurrentDisplayableFactory__uget_openGlReadydisplayable(this)
    return 0
    return 0
}
func CurrentDisplayableFactory__m_setRunnable_1__pO(this int64, p_runnable int64) int64 {
    var l_runnable int64 = p_runnable
    _ = l_runnable
        PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentDisplayableFactory__uget_RUNNABLE(this)), jm_toString_1__hO__xGameRunnable(CurrentDisplayableFactory__uget_stringUtil(this), l_runnable))), this, CurrentDisplayableFactory__uget_SET_RUNNABLE(this))
        if (jexc != 0) {
    return 0
    }
        CurrentDisplayableFactory__uset_runnable(this, l_runnable)
        if jt(jb(CurrentDisplayableFactory__uget_usedRunnable(this) != CurrentDisplayableFactory__uget_runnable(this))) {
            jm_update_0(this)
            if (jexc != 0) {
    return 0
    }
        } else {
            PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentDisplayableFactory__uget_RUNNABLE_WAS_ALREADY_IN_USE(this)), jm_toString_1__hO__xGameRunnable(CurrentDisplayableFactory__uget_stringUtil(this), l_runnable))), this, CurrentDisplayableFactory__uget_SET_RUNNABLE(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CurrentDisplayableFactory__m_clearRunnable_0(this int64) int64 {
        PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentDisplayableFactory__uget_RUNNABLE(this)), jm_toString_1__hU(CurrentDisplayableFactory__uget_stringUtil(this), NullRunnable__s_getInstance_0()))), this, CurrentDisplayableFactory__uget_CLEAR_RUNNABLE(this))
        if (jexc != 0) {
    return 0
    }
        jm_setUsedRunnable_1__hU(this, NullWaitGameRunnable__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CurrentDisplayableFactory__m_update_0(this int64) int64 {
        {
            var l_commonSeps int64 = CommonSeps__s_getInstance_0()
            _ = l_commonSeps
            if (jexc != 0) {
    return 0
    }
            var l_features int64 = Features__s_getInstance_0()
            _ = l_features
            if (jexc != 0) {
    return 0
    }
            var l_stringMaker int64 = StringMaker__new_0()
            _ = l_stringMaker
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringMaker, jm_toString_1__hO(CurrentDisplayableFactory__uget_stringUtil(this), CurrentDisplayableFactory__uget_openGlReadydisplayable(this)))
            if (jexc != 0) {
    return 0
    }
            if jt(jb(jt(SWTUtil__sget_isSWT()) && jt(jnot(jm_isDefault_1__hU(l_features, jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0())))))) {
                PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hU(jm_append_1__hS(jm_append_1__hU(l_stringMaker, jgetf_SPACE(l_commonSeps)), SWTUtil__sget_SWT()), jgetf_SPACE(l_commonSeps)), CurrentDisplayableFactory__uget_RUNNABLE(this)), jm_toString_1__hU(CurrentDisplayableFactory__uget_stringUtil(this), NullRunnable__s_getInstance_0()))), this, jgetf_UPDATE(CurrentDisplayableFactory__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
                jm_setUsedRunnable_1__hU(this, NullWaitGameRunnable__s_getInstance_0())
                if (jexc != 0) {
    return 0
    }
            } else if jt(J2MEUtil__s_isHTML_0()) {
                PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hU(jm_append_1__hS(jm_append_1__hU(l_stringMaker, jgetf_SPACE(l_commonSeps)), jgetf_HTML(GraphicsStrings__s_getInstance_0())), jgetf_SPACE(l_commonSeps)), CurrentDisplayableFactory__uget_RUNNABLE(this)), jm_toString_1__hO(CurrentDisplayableFactory__uget_stringUtil(this), CurrentDisplayableFactory__uget_runnable(this)))), this, jgetf_UPDATE(CurrentDisplayableFactory__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
                jm_setUsedRunnable_1__hO(this, CurrentDisplayableFactory__uget_runnable(this))
                if (jexc != 0) {
    return 0
    }
            } else if jt(jb(jt(jb(jt(jb(jisa(jclass(CurrentDisplayableFactory__uget_openGlReadydisplayable(this)), jcid_DemoCanvas))) || jt(jb(jisa(jclass(CurrentDisplayableFactory__uget_openGlReadydisplayable(this)), jcid_AllBinaryGameCanvas))))) || jt(jm_isDefault_1__hU(l_features, jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))))) {
                PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hU(jm_append_1__hS(jm_append_1__hU(l_stringMaker, jgetf_SPACE(l_commonSeps)), jm_toString_0(jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))), jgetf_SPACE(l_commonSeps)), CurrentDisplayableFactory__uget_RUNNABLE(this)), jm_toString_1__hO(CurrentDisplayableFactory__uget_stringUtil(this), CurrentDisplayableFactory__uget_runnable(this)))), this, jgetf_UPDATE(CurrentDisplayableFactory__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
                jm_setUsedRunnable_1__hO(this, CurrentDisplayableFactory__uget_runnable(this))
                if (jexc != 0) {
    return 0
    }
            } else {
                PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(l_stringMaker, CurrentDisplayableFactory__uget_RUNNABLE(this)), jm_toString_1__hU(CurrentDisplayableFactory__uget_stringUtil(this), NullRunnable__s_getInstance_0()))), this, jgetf_UPDATE(CurrentDisplayableFactory__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
                jm_setUsedRunnable_1__hU(this, NullWaitGameRunnable__s_getInstance_0())
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func CurrentDisplayableFactory__m_getDisplayable_0(this int64) int64 {
        return CurrentDisplayableFactory__uget_displayable(this)
    return 0
    return 0
}
func CurrentDisplayableFactory__m_getUsedRunnable_0(this int64) int64 {
        return CurrentDisplayableFactory__uget_usedRunnable(this)
    return 0
    return 0
}
func CurrentDisplayableFactory__m_setUsedRunnable_1__pO(this int64, p_usedRunnable int64) int64 {
    var l_usedRunnable int64 = p_usedRunnable
    _ = l_usedRunnable
        PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CurrentDisplayableFactory__uget_RUNNABLE(this)), jm_toString_1__hO(CurrentDisplayableFactory__uget_stringUtil(this), CurrentDisplayableFactory__uget_runnable(this))), jgetf_COLON_SEP(CommonSeps__s_getInstance_0())), jm_toString_1__hO__xGameRunnable(CurrentDisplayableFactory__uget_stringUtil(this), l_usedRunnable))), this, CurrentDisplayableFactory__uget_SET_USED_RUNNABLE(this))
        if (jexc != 0) {
    return 0
    }
        CurrentDisplayableFactory__uset_usedRunnable(this, l_usedRunnable)
    return 0
    return 0
}
var jls_c5b4860b7be1 int64 = 0
var jls_228a820c29dd int64 = 0
var jls_9635f1c43134 int64 = 0
var jls_905cf1a92c90 int64 = 0
var jls_3530c03f4a7f int64 = 0
var jls_f51971fd3f2f int64 = 0
var jls_d1ba7b1c9441 int64 = 0

