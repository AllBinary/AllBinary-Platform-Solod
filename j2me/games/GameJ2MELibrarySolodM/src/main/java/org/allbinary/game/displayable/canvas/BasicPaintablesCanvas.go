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

// jclass BasicPaintablesCanvas extends GameCommandCanvas
// jfield BasicPaintablesCanvas paintableArray colorFillPaintable
var BasicPaintablesCanvas__sinit int64 = 0
func BasicPaintablesCanvas__clinit() int64 {
    if (BasicPaintablesCanvas__sinit != 0) {
        return 0
    }
    BasicPaintablesCanvas__sinit = 1
    GameCommandCanvas__clinit()
    return 0
    return 0
}
func BasicPaintablesCanvas__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicPaintablesCanvas__init_4(this int64, p_cmdListener int64, p_name int64, p_allBinaryGameLayerManager int64, p_paintableArray int64) int64 {
    var l_cmdListener int64 = p_cmdListener
    _ = l_cmdListener
    var l_name int64 = p_name
    _ = l_name
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
    var l_paintableArray int64 = p_paintableArray
    _ = l_paintableArray
        GameCommandCanvas__init_4(this, l_cmdListener, l_name, jm_getBackgroundBasicColor_0(l_allBinaryGameLayerManager), jm_getForegroundBasicColor_0(l_allBinaryGameLayerManager))
        if (jexc != 0) {
    return 0
    }
        BasicPaintablesCanvas__initFields(this)
        BasicPaintablesCanvas__uset_paintableArray(this, l_paintableArray)
        BasicPaintablesCanvas__uset_colorFillPaintable(this, jm_getInstance_2__hUZ(ColorFillPaintableFactory__s_getInstance_0(), jm_getBackgroundBasicColor_0(l_allBinaryGameLayerManager), 0))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicPaintablesCanvas__new_4(p_cmdListener int64, p_name int64, p_allBinaryGameLayerManager int64, p_paintableArray int64) int64 {
    BasicPaintablesCanvas__clinit()
    var this int64 = jnew(jcid_BasicPaintablesCanvas, jsize_BasicPaintablesCanvas)
    _ = this
    BasicPaintablesCanvas__init_4(this, p_cmdListener, p_name, p_allBinaryGameLayerManager, p_paintableArray)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicPaintablesCanvas__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_paint_1__hO__xGraphics(BasicPaintablesCanvas__uget_colorFillPaintable(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_setColor_1__hU(l_graphics, BasicPaintablesCanvas__uget_foregroundColor(this))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(BasicPaintablesCanvas__uget_paintableArray(this)) - 1)
        _ = l_index
            var jfirst_N79104 bool = true
_ = jfirst_N79104
            for {
                if (!jfirst_N79104) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N79104 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jm_paint_1__hO__xGraphics(jr_aget(BasicPaintablesCanvas__uget_paintableArray(this), l_index), l_graphics)
            if (jexc != 0) {
    break
    }
            }
        }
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

