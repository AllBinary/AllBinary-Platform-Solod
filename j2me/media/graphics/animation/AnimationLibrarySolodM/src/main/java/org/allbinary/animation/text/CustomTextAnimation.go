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
// jpackage org.allbinary.animation.text

// jclass CustomTextAnimation extends TextAnimation implements TextInterface
// jfield CustomTextAnimation fontDebugFactory fontSize font lastText hasChanged textWidth
var CustomTextAnimation__sinit int64 = 0
func CustomTextAnimation__clinit() int64 {
    if (CustomTextAnimation__sinit != 0) {
        return 0
    }
    CustomTextAnimation__sinit = 1
    TextAnimation__clinit()
    return 0
    return 0
}
func CustomTextAnimation__initFields(this int64) int64 {
    CustomTextAnimation__uset_fontDebugFactory(this, FontDebugFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    CustomTextAnimation__uset_lastText(this, jgetf_INIT_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    CustomTextAnimation__uset_hasChanged(this, 1)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CustomTextAnimation__init_3(this int64, p_text int64, p_fontSize int64, p_animationBehavior int64) int64 {
    var l_text int64 = p_text
    _ = l_text
    var l_fontSize int64 = p_fontSize
    _ = l_fontSize
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        TextAnimation__init_2(this, l_text, l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        CustomTextAnimation__initFields(this)
        CustomTextAnimation__uset_fontSize(this, l_fontSize)
        CustomTextAnimation__uset_font(this, Font__s_getFont_3__hIII(Font__sget_FACE_SYSTEM(), Font__sget_STYLE_PLAIN(), l_fontSize))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextAnimation__new_3(p_text int64, p_fontSize int64, p_animationBehavior int64) int64 {
    CustomTextAnimation__clinit()
    var this int64 = jnew(jcid_CustomTextAnimation, jsize_CustomTextAnimation)
    _ = this
    CustomTextAnimation__init_3(this, p_text, p_fontSize, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CustomTextAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_process_1__hO__xGraphics(CustomTextAnimation__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        var l_existingFont int64 = jm_getFont_0(l_graphics)
        _ = l_existingFont
        if (jexc != 0) {
    return 0
    }
        jm_setFont_2__hOO(CustomTextAnimation__uget_fontDebugFactory(this), CustomTextAnimation__uget_font(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        TextAnimation__m_paintXYNoUpdate_3__hOII__xGraphics_int_int(this, l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        jm_setFont_2__hOO__xFont_Graphics(CustomTextAnimation__uget_fontDebugFactory(this), l_existingFont, l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextAnimation__m_setScale_2__pDD(this int64, p_scaleX int64, p_scaleY int64) int64 {
    var l_scaleX int64 = p_scaleX
    _ = l_scaleX
    var l_scaleY int64 = p_scaleY
    _ = l_scaleY
        if jt(jb(jf(l_scaleX) != jf(l_scaleY))) {
            jthrow(RuntimeException__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        CustomTextAnimation__uset_hasChanged(this, 1)
        CustomTextAnimation__uset_font(this, Font__s_getFont_3__hIII(Font__sget_FACE_SYSTEM(), Font__sget_STYLE_PLAIN(), jr_d2i((jd2f(jd(jf(jd2f(jl2d(CustomTextAnimation__uget_fontSize(this)))) * jf(l_scaleX)))))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextAnimation__m_setTextWithOnMeasure_2__pSO(this int64, p_text int64, p_textChangeListener int64) int64 {
    var l_text int64 = p_text
    _ = l_text
    var l_textChangeListener int64 = p_textChangeListener
    _ = l_textChangeListener
        TextAnimation__m_setTextWithOnMeasure_2__hSO__xString_TextChangeListener(this, l_text, l_textChangeListener)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextAnimation__m_setText_1__pS(this int64, p_text int64) int64 {
    var l_text int64 = p_text
    _ = l_text
        if jt(jb(CustomTextAnimation__uget_lastText(this) != l_text)) {
            CustomTextAnimation__uset_hasChanged(this, 1)
            CustomTextAnimation__uset_lastText(this, l_text)
            TextAnimation__m_setText_1__hS(this, l_text)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CustomTextAnimation__m_getText_0(this int64) int64 {
        return CustomTextAnimation__uget_lastText(this)
    return 0
    return 0
}
func CustomTextAnimation__m_getWidth_0(this int64) int64 {
        if jt(CustomTextAnimation__uget_hasChanged(this)) {
            CustomTextAnimation__uset_textWidth(this, jm_stringWidth_1__hU(CustomTextAnimation__uget_font(this), jr_aget(CustomTextAnimation__uget_textArrayP(this), 0)))
            if (jexc != 0) {
    return 0
    }
            CustomTextAnimation__uset_hasChanged(this, 0)
        }
        return CustomTextAnimation__uget_textWidth(this)
    return 0
    return 0
}
func CustomTextAnimation__m_getFontHeight_0(this int64) int64 {
        return jm_getHeight_0(CustomTextAnimation__uget_font(this))
    return 0
    return 0
}

