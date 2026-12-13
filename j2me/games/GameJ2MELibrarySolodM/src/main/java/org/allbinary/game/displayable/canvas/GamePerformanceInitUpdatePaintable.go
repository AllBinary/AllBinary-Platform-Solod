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

// jclass GamePerformanceInitUpdatePaintable extends InitUpdatePaintable implements UpdateMyFontInterface
// jfield GamePerformanceInitUpdatePaintable halfHeight yArray myFontProcessor baseRefreshHelperCharArray defaultStringWidth RED
var GamePerformanceInitUpdatePaintable__sinit int64 = 0
func GamePerformanceInitUpdatePaintable__clinit() int64 {
    if (GamePerformanceInitUpdatePaintable__sinit != 0) {
        return 0
    }
    GamePerformanceInitUpdatePaintable__sinit = 1
    InitUpdatePaintable__clinit()
    return 0
    return 0
}
func GamePerformanceInitUpdatePaintable__initFields(this int64) int64 {
    GamePerformanceInitUpdatePaintable__uset_halfHeight(this, jm_getLastHalfHeight_0(DisplayInfoSingleton__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    GamePerformanceInitUpdatePaintable__uset_yArray(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(8), 0, ji(GamePerformanceInitUpdatePaintable__uget_halfHeight(this) + 30)), 1, ji(GamePerformanceInitUpdatePaintable__uget_halfHeight(this) + 30)), 2, ji(ji(GamePerformanceInitUpdatePaintable__uget_halfHeight(this) + 30) + 15)), 3, ji(ji(GamePerformanceInitUpdatePaintable__uget_halfHeight(this) + 30) + 15)), 4, ji(ji(GamePerformanceInitUpdatePaintable__uget_halfHeight(this) + 30) + 30)), 5, ji(ji(GamePerformanceInitUpdatePaintable__uget_halfHeight(this) + 30) + 30)), 6, ji(ji(GamePerformanceInitUpdatePaintable__uget_halfHeight(this) + 30) + 45)), 7, ji(ji(GamePerformanceInitUpdatePaintable__uget_halfHeight(this) + 30) + 45)))
    if (jexc != 0) {
        return 0
    }
    GamePerformanceInitUpdatePaintable__uset_myFontProcessor(this, UpdateMyFontProcessor__new_1(this))
    if (jexc != 0) {
        return 0
    }
    GamePerformanceInitUpdatePaintable__uset_baseRefreshHelperCharArray(this, jr_newArray2(0, 0))
    if (jexc != 0) {
        return 0
    }
    GamePerformanceInitUpdatePaintable__uset_RED(this, jm_intValue_0(jgetf_RED(BasicColorFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GamePerformanceInitUpdatePaintable__init_0(this int64) int64 {
    InitUpdatePaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GamePerformanceInitUpdatePaintable__initFields(this)
    return 0
}
func GamePerformanceInitUpdatePaintable__new_0() int64 {
    GamePerformanceInitUpdatePaintable__clinit()
    var this int64 = jnew(jcid_GamePerformanceInitUpdatePaintable, jsize_GamePerformanceInitUpdatePaintable)
    _ = this
    GamePerformanceInitUpdatePaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GamePerformanceInitUpdatePaintable__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        GamePerformanceInitUpdatePaintable__uset_defaultStringWidth(this, MyFontProcessor__s_defaultStringWidth_2__hOI__xFont_int(l_font, 2))
        if (jexc != 0) {
    return 0
    }
        GamePerformanceInitUpdatePaintable__uset_myFontProcessor(this, MyFontProcessor__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GamePerformanceInitUpdatePaintable__m_init_0(this int64) int64 {
    return 0
    return 0
}
func GamePerformanceInitUpdatePaintable__m_update_0(this int64) int64 {
        GamePerformanceInitUpdatePaintable__uset_baseRefreshHelperCharArray(this, jm_to2DCharArray_0(GameStatisticsFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GamePerformanceInitUpdatePaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_process_1__hO__xGraphics(GamePerformanceInitUpdatePaintable__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_setColor_1__hI(l_graphics, GamePerformanceInitUpdatePaintable__uget_RED(this))
        if (jexc != 0) {
    return 0
    }
        var l_charArray int64 = 0
        _ = l_charArray
        var l_charArray2 int64 = 0
        _ = l_charArray2
        var l_size2 int64 = 0
        _ = l_size2
        var l_size3 int64 = 0
        _ = l_size3
        var l_size int64 = ji(jr_alen(GamePerformanceInitUpdatePaintable__uget_baseRefreshHelperCharArray(this)) - 2)
        _ = l_size
        {
            var l_index int64 = l_size
        _ = l_index
            var jfirst_N71240 bool = true
_ = jfirst_N71240
            for {
                if (!jfirst_N71240) {
                    l_index = ji(l_index - 2)
                }
                jfirst_N71240 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_charArray = jr_aget(GamePerformanceInitUpdatePaintable__uget_baseRefreshHelperCharArray(this), l_index)
            if (jexc != 0) {
    break
    }
            l_charArray2 = jr_aget(GamePerformanceInitUpdatePaintable__uget_baseRefreshHelperCharArray(this), ji(l_index + 1))
            if (jexc != 0) {
    break
    }
            l_size2 = jr_alen(l_charArray)
            l_size3 = jr_alen(l_charArray2)
            jm_drawChars_6__hAIIIII(l_graphics, l_charArray, 0, l_size2, 0, jr_aget(GamePerformanceInitUpdatePaintable__uget_yArray(this), l_index), 0)
            if (jexc != 0) {
    break
    }
            jm_drawChars_6__hAIIIII(l_graphics, l_charArray2, 0, l_size3, ji(l_size2 * GamePerformanceInitUpdatePaintable__uget_defaultStringWidth(this)), jr_aget(GamePerformanceInitUpdatePaintable__uget_yArray(this), ji(l_index + 1)), 0)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

