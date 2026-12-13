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
// jpackage org.allbinary.game.paint

// jclass MainGameDemoStatePaintable extends Paintable
// jfield MainGameDemoStatePaintable ownershipPaintableInterface menuPaintableInterface
var MainGameDemoStatePaintable__sinit int64 = 0
func MainGameDemoStatePaintable__clinit() int64 {
    if (MainGameDemoStatePaintable__sinit != 0) {
        return 0
    }
    MainGameDemoStatePaintable__sinit = 1
    Paintable__clinit()
    return 0
    return 0
}
func MainGameDemoStatePaintable__initFields(this int64) int64 {
    return 0
    return 0
}
func MainGameDemoStatePaintable__init_2(this int64, p_ownershipPaintableInterface int64, p_menuPaintableInterface int64) int64 {
    var l_ownershipPaintableInterface int64 = p_ownershipPaintableInterface
    _ = l_ownershipPaintableInterface
    var l_menuPaintableInterface int64 = p_menuPaintableInterface
    _ = l_menuPaintableInterface
    Paintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    MainGameDemoStatePaintable__initFields(this)
        MainGameDemoStatePaintable__uset_ownershipPaintableInterface(this, l_ownershipPaintableInterface)
        MainGameDemoStatePaintable__uset_menuPaintableInterface(this, l_menuPaintableInterface)
    return 0
    return 0
}
func MainGameDemoStatePaintable__new_2(p_ownershipPaintableInterface int64, p_menuPaintableInterface int64) int64 {
    MainGameDemoStatePaintable__clinit()
    var this int64 = jnew(jcid_MainGameDemoStatePaintable, jsize_MainGameDemoStatePaintable)
    _ = this
    MainGameDemoStatePaintable__init_2(this, p_ownershipPaintableInterface, p_menuPaintableInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MainGameDemoStatePaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_paint_1__hO__xGraphics(MainGameDemoStatePaintable__uget_menuPaintableInterface(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(MainGameDemoStatePaintable__uget_ownershipPaintableInterface(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MainGameDemoStatePaintable__m_getOwnershipPaintableInterface_0(this int64) int64 {
        return MainGameDemoStatePaintable__uget_ownershipPaintableInterface(this)
    return 0
    return 0
}
func MainGameDemoStatePaintable__m_getMenuPaintableInterface_0(this int64) int64 {
        return MainGameDemoStatePaintable__uget_menuPaintableInterface(this)
    return 0
    return 0
}

