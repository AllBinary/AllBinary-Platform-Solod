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

// jclass MyFormUtil extends Object
// jfield MyFormUtil logUtil commonStrings popupMenuRectangle
var MyFormUtil__sinit int64 = 0
var MyFormUtil__sv_instance int64 = 0
func MyFormUtil__sget_instance() int64 {
    MyFormUtil__clinit()
    return MyFormUtil__sv_instance
    return 0
}
func MyFormUtil__sset_instance(v int64) int64 {
    MyFormUtil__clinit()
    MyFormUtil__sv_instance = v
    return v
    return 0
}
func MyFormUtil__clinit() int64 {
    if (MyFormUtil__sinit != 0) {
        return 0
    }
    MyFormUtil__sinit = 1
    Object__clinit()
    MyFormUtil__sv_instance = MyFormUtil__new_0()
    return 0
    return 0
}
func MyFormUtil__initFields(this int64) int64 {
    MyFormUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    MyFormUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    MyFormUtil__uset_popupMenuRectangle(this, RectangleFactory__sget_SINGLETON())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MyFormUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return MyFormUtil__initFields(this)
    return 0
}
func MyFormUtil__new_0() int64 {
    MyFormUtil__clinit()
    var this int64 = jnew(jcid_MyFormUtil, jsize_MyFormUtil)
    _ = this
    MyFormUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MyFormUtil__s_getInstance_0() int64 {
    MyFormUtil__clinit()
        return MyFormUtil__sget_instance()
    return 0
    return 0
}
func MyFormUtil__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        var l_isOpenGL int64 = jm_isDefault_1__hU(l_features, jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))
        _ = l_isOpenGL
        if (jexc != 0) {
    return 0
    }
        var jif_N77301 int64 = 0
    if jt(jb(jt(jm_isJOGL_0(SWTJOGLProcessor__s_getInstance_0())) && jt(l_isOpenGL))) {
    jif_N77301 = 2
    } else {
    jif_N77301 = 3
    }
    var l_TOTAL_CHAR_WIDTH int64 = jif_N77301
        _ = l_TOTAL_CHAR_WIDTH
        if (jexc != 0) {
    return 0
    }
        var l_width int64 = MyFontProcessor__s_defaultStringWidth_2__hOI__xFont_int(l_font, l_TOTAL_CHAR_WIDTH)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_pointFactory int64 = PointFactory__s_getInstance_0()
        _ = l_pointFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getLastHeight_0(l_displayInfo) < 320)) {
            MyFormUtil__uset_popupMenuRectangle(this, Rectangle__new_3(jm_createXY_2__hII(l_pointFactory, 0, 25), l_width, ji((ji(jm_getHeight_0(l_font) * 4)) + 2)))
            if (jexc != 0) {
    return 0
    }
        } else {
            MyFormUtil__uset_popupMenuRectangle(this, Rectangle__new_3(jm_createXY_2__hII(l_pointFactory, 0, ji(jm_getLastHalfHeight_0(l_displayInfo) - 70)), l_width, (ji(jm_getHeight_0(l_font) * 5))))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func MyFormUtil__m_getPopupMenuRectangle_0(this int64) int64 {
        return MyFormUtil__uget_popupMenuRectangle(this)
    return 0
    return 0
}

