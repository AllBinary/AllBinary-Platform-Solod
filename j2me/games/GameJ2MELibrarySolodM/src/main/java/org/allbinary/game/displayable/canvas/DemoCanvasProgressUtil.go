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

// jclass DemoCanvasProgressUtil extends Object
var DemoCanvasProgressUtil__sinit int64 = 0
func DemoCanvasProgressUtil__clinit() int64 {
    if (DemoCanvasProgressUtil__sinit != 0) {
        return 0
    }
    DemoCanvasProgressUtil__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func DemoCanvasProgressUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func DemoCanvasProgressUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DemoCanvasProgressUtil__initFields(this)
    return 0
}
func DemoCanvasProgressUtil__new_0() int64 {
    DemoCanvasProgressUtil__clinit()
    var this int64 = jnew(jcid_DemoCanvasProgressUtil, jsize_DemoCanvasProgressUtil)
    _ = this
    DemoCanvasProgressUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DemoCanvasProgressUtil__s_showProgress_1__pO(p_demoCanvas int64) int64 {
    DemoCanvasProgressUtil__clinit()
    var l_demoCanvas int64 = p_demoCanvas
    _ = l_demoCanvas
        DemoCanvasProgressUtil__s_showProgressOptionallyInTheBackground_2__hOZ__xDemoCanvas_boolean(l_demoCanvas, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DemoCanvasProgressUtil__s_showProgressOptionallyInTheBackground_2__pOZ(p_demoCanvas int64, p_background int64) int64 {
    DemoCanvasProgressUtil__clinit()
    var l_demoCanvas int64 = p_demoCanvas
    _ = l_demoCanvas
    var l_background int64 = p_background
    _ = l_background
        var l_progressCanvas int64 = ProgressCanvasFactory__s_getInstance_0()
        _ = l_progressCanvas
        if (jexc != 0) {
    return 0
    }
        jm_startBackground_1__hZ(l_progressCanvas, l_background)
        if (jexc != 0) {
    return 0
    }
        var l_paintableArray int64 = jr_newArray(2)
        _ = l_paintableArray
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_paintableArray, 0, l_progressCanvas)
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_paintableArray, 1, jm_getDefaultPaintableInterface_0(l_demoCanvas))
        if (jexc != 0) {
    return 0
    }
        jm_setDefaultPaintableInterface_1__hO__xPaintableComposite(l_demoCanvas, PaintableComposite__new_1(l_paintableArray))
        if (jexc != 0) {
    return 0
    }
        jm_setPaintableInterface_1__hU(l_demoCanvas, jm_getDefaultPaintableInterface_0(l_demoCanvas))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

