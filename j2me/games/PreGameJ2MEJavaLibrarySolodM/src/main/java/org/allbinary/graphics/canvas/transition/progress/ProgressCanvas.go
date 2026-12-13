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
// jpackage org.allbinary.graphics.canvas.transition.progress

// jclass ProgressCanvas extends RunnableCanvas implements PaintableInterface UpdateMyFontInterface
// jfield ProgressCanvas hasPainted backgroundBasicColor GAUGE_PAINTABLE maxValue gauge TEXT updateMyFontProcessor myFontProcessor allbinaryMidlet value text background paintable inProgress IN_GAME_PROCESSOR inGameProcessor progressEndListener backgroundLabel START_BACKGROUND ADD_PORTION ADD_EARLY_PORTION
var ProgressCanvas__sinit int64 = 0
func ProgressCanvas__clinit() int64 {
    if (ProgressCanvas__sinit != 0) {
        return 0
    }
    ProgressCanvas__sinit = 1
    RunnableCanvas__clinit()
    return 0
    return 0
}
func ProgressCanvas__initFields(this int64) int64 {
    ProgressCanvas__uset_GAUGE_PAINTABLE(this, ProgressPaintable__new_1(this))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_maxValue(this, jd(100.0))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_TEXT(this, jgetf_LOADING(ProgressCanvas__uget_commonStrings(this)))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_updateMyFontProcessor(this, UpdateMyFontProcessor__new_1(this))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_myFontProcessor(this, ProgressCanvas__uget_updateMyFontProcessor(this))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_allbinaryMidlet(this, AllBinaryMidlet__s_getNullInstance_0())
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_text(this, ProgressCanvas__uget_TEXT(this))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_background(this, 1)
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_paintable(this, ProgressCanvas__uget_GAUGE_PAINTABLE(this))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_inProgress(this, 0)
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_IN_GAME_PROCESSOR(this, ProgressCanvas_1__new_1(this))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_inGameProcessor(this, Processor__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_progressEndListener(this, ProgressEndListener__sget_instance())
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_backgroundLabel(this, jr_literal(&jls_ef8d79ae056a, "Background AI Game Loading..."))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_START_BACKGROUND(this, jr_literal(&jls_4104685695c4, "startBackground"))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_ADD_PORTION(this, jr_literal(&jls_5ecc088b1cb0, "addPortion"))
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas__uset_ADD_EARLY_PORTION(this, jr_literal(&jls_d23a3d54bb3e, "addEarlyPortion"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ProgressCanvas__init_3(this int64, p_title int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_title int64 = p_title
    _ = l_title
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        RunnableCanvas__init_3(this, NullCommandListener__sget_NULL_COMMAND_LISTENER(), jgetf_EMPTY_CHILD_NAME_LIST(CanvasStrings__s_getInstance_0()), 0)
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__initFields(this)
        ProgressCanvas__uset_backgroundBasicColor(this, l_backgroundBasicColor)
        ProgressCanvas__uset_gauge(this, ABCustomGaugeItem__new_5(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), jr_d2i(ProgressCanvas__uget_maxValue(this)), 0, l_backgroundBasicColor, l_foregroundBasicColor))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ProgressCanvas__new_3(p_title int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    ProgressCanvas__clinit()
    var this int64 = jnew(jcid_ProgressCanvas, jsize_ProgressCanvas)
    _ = this
    ProgressCanvas__init_3(this, p_title, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ProgressCanvas__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        jm_setHeight_1__hI(ProgressCanvas__uget_gauge(this), ji(jm_getHeight_0(l_font) + 2))
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_myFontProcessor(this, MyFontProcessor__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ProgressCanvas__m_init_1__pO(this int64, p_gameMidlet int64) int64 {
    var l_gameMidlet int64 = p_gameMidlet
    _ = l_gameMidlet
        ProgressCanvas__uset_allbinaryMidlet(this, l_gameMidlet)
    return 0
    return 0
}
func ProgressCanvas__m_update_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}
func ProgressCanvas__m_initCommands_1__pO(this int64, p_cmdListener int64) int64 {
    var l_cmdListener int64 = p_cmdListener
    _ = l_cmdListener
    return 0
    return 0
}
func ProgressCanvas__m_getMaxValue_0(this int64) int64 {
        return ProgressCanvas__uget_maxValue(this)
    return 0
    return 0
}
func ProgressCanvas__m_start_0(this int64) int64 {
        jm_putF_3__hSOS(ProgressCanvas__uget_logUtil(this), jgetf_START(ProgressCanvas__uget_commonStrings(this)), this, jgetf_START_METHOD_NAME(ProgressCanvas__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_setBackground_1__hZ(this, 1)
        if (jexc != 0) {
    return 0
    }
        jm_setHeight_1__hI(ProgressCanvas__uget_gauge(this), 30)
        if (jexc != 0) {
    return 0
    }
        jm_setLabel_1__hS(ProgressCanvas__uget_gauge(this), jgetf_PLEASE_WAIT(ProgressCanvas__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_setText_1__hS(this, ProgressCanvas__uget_TEXT(this))
        if (jexc != 0) {
    return 0
    }
        jm_setValue_1__hI(this, 0)
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_inGameProcessor(this, Processor__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_paintable(this, ProgressCanvas__uget_GAUGE_PAINTABLE(this))
        ProgressCanvas__uset_inProgress(this, 1)
    return 0
    return 0
}
func ProgressCanvas__m_startBackground_1__pZ(this int64, p_background int64) int64 {
    var l_background int64 = p_background
    _ = l_background
        jm_putF_3__hSOS(ProgressCanvas__uget_logUtil(this), jgetf_START(ProgressCanvas__uget_commonStrings(this)), this, ProgressCanvas__uget_START_BACKGROUND(this))
        if (jexc != 0) {
    return 0
    }
        jm_setBackground_1__hZ(this, l_background)
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_myFontProcessor(this, ProgressCanvas__uget_updateMyFontProcessor(this))
        jm_setLabel_1__hS(ProgressCanvas__uget_gauge(this), ProgressCanvas__uget_backgroundLabel(this))
        if (jexc != 0) {
    return 0
    }
        jm_setText_1__hS(this, ProgressCanvas__uget_TEXT(this))
        if (jexc != 0) {
    return 0
    }
        jm_setValue_1__hI(this, 0)
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_inGameProcessor(this, Processor__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_paintable(this, ProgressCanvas__uget_GAUGE_PAINTABLE(this))
    return 0
    return 0
}
func ProgressCanvas__m_endActual_0(this int64) int64 {
        jm_commandAction_2__hUU(ProgressCanvas__uget_allbinaryMidlet(this), jgetf_SHOW_GAME_CANVAS(GameCommandsFactory__s_getInstance_0()), NullCanvas__sget_NULL_CANVAS())
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_inProgress(this, 0)
        jm_inGame_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ProgressCanvas__m_inGame_0(this int64) int64 {
        jm_onEndEvent_0(ProgressCanvas__uget_progressEndListener(this))
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_inGameProcessor(this, ProgressCanvas__uget_IN_GAME_PROCESSOR(this))
    return 0
    return 0
}
func ProgressCanvas__m_end_0(this int64) int64 {
        jm_putF_3__hSOS(ProgressCanvas__uget_logUtil(this), jgetf_START(ProgressCanvas__uget_commonStrings(this)), this, jgetf_END_METHOD_NAME(ProgressCanvas__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_setValue_1__hD(ProgressCanvas__uget_gauge(this), jm_getMaxValue_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_endActual_0(this)
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_paintable(this, NullPaintable__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ProgressCanvas__m_endFromInitialLazyLoadingComplete_0(this int64) int64 {
        jm_onEndEvent_0(ProgressCanvas__uget_progressEndListener(this))
        if (jexc != 0) {
    return 0
    }
        jm_setValue_1__hD(ProgressCanvas__uget_gauge(this), jm_getMaxValue_0(this))
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_inGameProcessor(this, ProgressCanvas__uget_IN_GAME_PROCESSOR(this))
    return 0
    return 0
}
func ProgressCanvas__m_isInGame_0(this int64) int64 {
        if jt(jb(ProgressCanvas__uget_inGameProcessor(this) == ProgressCanvas__uget_IN_GAME_PROCESSOR(this))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func ProgressCanvas__m_endIfPaintedSinceStart_0(this int64) int64 {
    return 0
    return 0
}
func ProgressCanvas__m_addEarlyPortion_3__pISI(this int64, p_value int64, p_text int64, p_index int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_text int64 = p_text
    _ = l_text
    var l_index int64 = p_index
    _ = l_index
        jm_setText_1__hS(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), l_text), jm_toString_0(jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), l_index)))))
        if (jexc != 0) {
    return 0
    }
        jm_setValue_1__hU(ProgressCanvas__uget_gauge(this), jd2f(jd(jf(jm_getValue_0(ProgressCanvas__uget_gauge(this))) + jf(jd2f(jd(jf(jm_getMaxValue_0(this)) / jf(jd2f(jl2d(l_value)))))))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ProgressCanvas__m_addPortion_3__pISI(this int64, p_value int64, p_text int64, p_index int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_text int64 = p_text
    _ = l_text
    var l_index int64 = p_index
    _ = l_index
        jm_setText_1__hS(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), l_text), jm_toString_0(jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), l_index)))))
        if (jexc != 0) {
    return 0
    }
        PreLogUtil__s_put_3__hSOS(ProgressCanvas__uget_text(this), this, ProgressCanvas__uget_ADD_PORTION(this))
        if (jexc != 0) {
    return 0
    }
        jm_setValue_1__hU(ProgressCanvas__uget_gauge(this), jd2f(jd(jf(jm_getValue_0(ProgressCanvas__uget_gauge(this))) + jf(jd2f(jd(jf(jm_getMaxValue_0(this)) / jf(jd2f(jl2d(l_value)))))))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ProgressCanvas__m_addNormalPortion_2__pIS(this int64, p_value int64, p_text int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_text int64 = p_text
    _ = l_text
        if jt(jb(ProgressCanvas__uget_text(this) != l_text)) {
            PreLogUtil__s_put_3__hSOS(l_text, this, ProgressCanvas__uget_ADD_PORTION(this))
            if (jexc != 0) {
    return 0
    }
        }
        jm_setText_1__hS(this, l_text)
        if (jexc != 0) {
    return 0
    }
        jm_setValue_1__hU(ProgressCanvas__uget_gauge(this), jd2f(jd(jf(jm_getValue_0(ProgressCanvas__uget_gauge(this))) + jf(jd2f(jd(jf(jm_getMaxValue_0(this)) / jf(jd2f(jl2d(l_value)))))))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ProgressCanvas__m_setValue_1__pI(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        ProgressCanvas__uset_value(this, jd2f(jl2d(l_value)))
        jm_setValue_1__hD(ProgressCanvas__uget_gauge(this), jd2f(jl2d(l_value)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ProgressCanvas__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_paint_1__hO__xGraphics(ProgressCanvas__uget_paintable(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ProgressCanvas__m_paint2_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_process_1__hO__xGraphics(ProgressCanvas__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_setColor_1__hI(l_graphics, jm_intValue_0(ProgressCanvas__uget_backgroundBasicColor(this)))
        if (jexc != 0) {
    return 0
    }
        jm_fillRect_4__hIIII(l_graphics, 0, 0, jm_getLastWidth_0(ProgressCanvas__uget_displayInfo(this)), jm_getLastHeight_0(ProgressCanvas__uget_displayInfo(this)))
        if (jexc != 0) {
    return 0
    }
        jm_paintXY_3__hOII__xGraphics_int_int(ProgressCanvas__uget_gauge(this), l_graphics, 0, 0)
        if (jexc != 0) {
    return 0
    }
        ProgressCanvas__uset_hasPainted(this, 1)
    return 0
    return 0
}
func ProgressCanvas__m_paintThreed_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}
func ProgressCanvas__m_getValue_0(this int64) int64 {
        return ProgressCanvas__uget_value(this)
    return 0
    return 0
}
func ProgressCanvas__m_setText_1__pS(this int64, p_text int64) int64 {
    var l_text int64 = p_text
    _ = l_text
        ProgressCanvas__uset_text(this, l_text)
    return 0
    return 0
}
func ProgressCanvas__m_getText_0(this int64) int64 {
        return ProgressCanvas__uget_text(this)
    return 0
    return 0
}
func ProgressCanvas__m_setBackground_1__pZ(this int64, p_background int64) int64 {
    var l_background int64 = p_background
    _ = l_background
        ProgressCanvas__uset_background(this, l_background)
    return 0
    return 0
}
func ProgressCanvas__m_isBackground_0(this int64) int64 {
        return ProgressCanvas__uget_background(this)
    return 0
    return 0
}

// jclass ProgressCanvas_1 extends Processor
// jfield ProgressCanvas_1 jouter pathFindingThreadPool
// jouter ProgressCanvas_1 ProgressCanvas
func ProgressCanvas_1__clinit() int64 {
    return 0
    return 0
}
func ProgressCanvas_1__initFields(this int64) int64 {
    ProgressCanvas_1__uset_pathFindingThreadPool(this, PathFindingThreadPool__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ProgressCanvas_1__new_1(p_jouter int64) int64 {
    var this int64 = jnew(jcid_ProgressCanvas_1, jsize_ProgressCanvas_1)
    _ = this
    ProgressCanvas_1__uset_jouter(this, p_jouter)
    Processor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ProgressCanvas_1__initFields(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ProgressCanvas_1__m_process_0(this int64) int64 {
            jm_runAPriorityTask_0(ProgressCanvas_1__uget_pathFindingThreadPool(this))
            if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_ef8d79ae056a int64 = 0
var jls_4104685695c4 int64 = 0
var jls_5ecc088b1cb0 int64 = 0
var jls_d23a3d54bb3e int64 = 0

