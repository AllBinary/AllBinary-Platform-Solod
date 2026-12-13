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

// jclass FormPaintable extends Paintable
// jfield FormPaintable form
var FormPaintable__sinit int64 = 0
func FormPaintable__clinit() int64 {
    if (FormPaintable__sinit != 0) {
        return 0
    }
    FormPaintable__sinit = 1
    Paintable__clinit()
    return 0
    return 0
}
func FormPaintable__initFields(this int64) int64 {
    return 0
    return 0
}
func FormPaintable__init_1(this int64, p_form int64) int64 {
    var l_form int64 = p_form
    _ = l_form
    Paintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    FormPaintable__initFields(this)
        FormPaintable__uset_form(this, l_form)
    return 0
    return 0
}
func FormPaintable__new_1(p_form int64) int64 {
    FormPaintable__clinit()
    var this int64 = jnew(jcid_FormPaintable, jsize_FormPaintable)
    _ = this
    FormPaintable__init_1(this, p_form)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FormPaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_paint_1__hO__xGraphics(FormPaintable__uget_form(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func FormPaintable__m_getForm_0(this int64) int64 {
        return FormPaintable__uget_form(this)
    return 0
    return 0
}

