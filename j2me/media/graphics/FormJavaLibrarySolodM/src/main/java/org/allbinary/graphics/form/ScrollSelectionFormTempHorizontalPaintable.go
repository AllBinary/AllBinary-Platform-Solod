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
// jpackage org.allbinary.graphics.form

// jclass ScrollSelectionFormTempHorizontalPaintable extends ItemIndexPaintable
// jfield ScrollSelectionFormTempHorizontalPaintable scrollSelectionForm
var ScrollSelectionFormTempHorizontalPaintable__sinit int64 = 0
func ScrollSelectionFormTempHorizontalPaintable__clinit() int64 {
    if (ScrollSelectionFormTempHorizontalPaintable__sinit != 0) {
        return 0
    }
    ScrollSelectionFormTempHorizontalPaintable__sinit = 1
    ItemIndexPaintable__clinit()
    return 0
    return 0
}
func ScrollSelectionFormTempHorizontalPaintable__initFields(this int64) int64 {
    return 0
    return 0
}
func ScrollSelectionFormTempHorizontalPaintable__init_1(this int64, p_scrollSelectionForm int64) int64 {
    var l_scrollSelectionForm int64 = p_scrollSelectionForm
    _ = l_scrollSelectionForm
    ItemIndexPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ScrollSelectionFormTempHorizontalPaintable__initFields(this)
        ScrollSelectionFormTempHorizontalPaintable__uset_scrollSelectionForm(this, l_scrollSelectionForm)
    return 0
    return 0
}
func ScrollSelectionFormTempHorizontalPaintable__new_1(p_scrollSelectionForm int64) int64 {
    ScrollSelectionFormTempHorizontalPaintable__clinit()
    var this int64 = jnew(jcid_ScrollSelectionFormTempHorizontalPaintable, jsize_ScrollSelectionFormTempHorizontalPaintable)
    _ = this
    ScrollSelectionFormTempHorizontalPaintable__init_1(this, p_scrollSelectionForm)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScrollSelectionFormTempHorizontalPaintable__m_paint_5__pOIOII(this int64, p_graphics int64, p_index int64, p_item int64, p_dx int64, p_dy int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        return jm_paintItemTempHorizontal_5__hOIOII__xGraphics_int_ABCustomItem_int_int(ScrollSelectionFormTempHorizontalPaintable__uget_scrollSelectionForm(this), l_graphics, l_index, l_item, l_dx, l_dy)
    return 0
    return 0
}

