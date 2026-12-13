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

// jclass AboutPaintable extends Paintable implements UpdateMyFontInterface
// jfield AboutPaintable displayInfoSingleton ABOUT info developers paintableArray myFontProcessor charHeight aboutBeginWidth infoBeginWidth developersBeginWidth anchor
var AboutPaintable__sinit int64 = 0
func AboutPaintable__clinit() int64 {
    if (AboutPaintable__sinit != 0) {
        return 0
    }
    AboutPaintable__sinit = 1
    Paintable__clinit()
    return 0
    return 0
}
func AboutPaintable__initFields(this int64) int64 {
    AboutPaintable__uset_displayInfoSingleton(this, DisplayInfoSingleton__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AboutPaintable__uset_ABOUT(this, jgetf_ABOUT(CanvasStrings__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    AboutPaintable__uset_paintableArray(this, jr_aput(jr_newArray(1), 0, this))
    if (jexc != 0) {
        return 0
    }
    AboutPaintable__uset_myFontProcessor(this, UpdateMyFontProcessor__new_1(this))
    if (jexc != 0) {
        return 0
    }
    AboutPaintable__uset_anchor(this, Anchor__sget_TOP_LEFT())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AboutPaintable__s_getInstance_2__pAA(p_info int64, p_developers int64) int64 {
    AboutPaintable__clinit()
    var l_info int64 = p_info
    _ = l_info
    var l_developers int64 = p_developers
    _ = l_developers
        return AboutPaintable__new_2(l_info, l_developers)
    return 0
    return 0
}
func AboutPaintable__init_2(this int64, p_info int64, p_developers int64) int64 {
    var l_info int64 = p_info
    _ = l_info
    var l_developers int64 = p_developers
    _ = l_developers
    Paintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AboutPaintable__initFields(this)
        AboutPaintable__uset_info(this, l_info)
        AboutPaintable__uset_infoBeginWidth(this, jr_newArray(jr_alen(AboutPaintable__uget_info(this))))
        if (jexc != 0) {
    return 0
    }
        AboutPaintable__uset_developers(this, l_developers)
        AboutPaintable__uset_developersBeginWidth(this, jr_newArray(jr_alen(AboutPaintable__uget_developers(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AboutPaintable__new_2(p_info int64, p_developers int64) int64 {
    AboutPaintable__clinit()
    var this int64 = jnew(jcid_AboutPaintable, jsize_AboutPaintable)
    _ = this
    AboutPaintable__init_2(this, p_info, p_developers)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AboutPaintable__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        AboutPaintable__uset_charHeight(this, jm_getHeight_0(l_font))
        if (jexc != 0) {
    return 0
    }
        AboutPaintable__uset_aboutBeginWidth(this, (jishr(jm_stringWidth_1__hS(l_font, AboutPaintable__uget_ABOUT(this)), 1)))
        if (jexc != 0) {
    return 0
    }
        var l_infoSize int64 = jr_alen(AboutPaintable__uget_info(this))
        _ = l_infoSize
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70383 bool = true
_ = jfirst_N70383
            for {
                if (!jfirst_N70383) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70383 = false
                if (!jt(jb(l_index < l_infoSize))) {
                    break
                }
            jr_aset(AboutPaintable__uget_infoBeginWidth(this), l_index, (jishr(jm_stringWidth_1__hS(l_font, jr_aget(AboutPaintable__uget_info(this), l_index)), 1)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(AboutPaintable__uget_developers(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70593 bool = true
_ = jfirst_N70593
            for {
                if (!jfirst_N70593) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70593 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jr_aset(AboutPaintable__uget_developersBeginWidth(this), l_index, (jishr(jm_stringWidth_1__hS(l_font, jr_aget(AboutPaintable__uget_developers(this), l_index)), 1)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        AboutPaintable__uset_myFontProcessor(this, MyFontProcessor__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AboutPaintable__m_getPaintableArrayInstance_0(this int64) int64 {
        return AboutPaintable__uget_paintableArray(this)
    return 0
    return 0
}
func AboutPaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_process_1__hO__xGraphics(AboutPaintable__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        var l_halfWidth int64 = jm_getLastHalfWidth_0(AboutPaintable__uget_displayInfoSingleton(this))
        _ = l_halfWidth
        if (jexc != 0) {
    return 0
    }
        jm_drawString_4__hSIII(l_graphics, AboutPaintable__uget_ABOUT(this), ji(l_halfWidth - AboutPaintable__uget_aboutBeginWidth(this)), ji(2 * AboutPaintable__uget_charHeight(this)), AboutPaintable__uget_anchor(this))
        if (jexc != 0) {
    return 0
    }
        var l_infoSize int64 = jr_alen(AboutPaintable__uget_info(this))
        _ = l_infoSize
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71124 bool = true
_ = jfirst_N71124
            for {
                if (!jfirst_N71124) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71124 = false
                if (!jt(jb(l_index < l_infoSize))) {
                    break
                }
            jm_drawString_4__hSIII(l_graphics, jr_aget(AboutPaintable__uget_info(this), l_index), ji(l_halfWidth - jr_aget(AboutPaintable__uget_infoBeginWidth(this), l_index)), ji((ji(4 + l_index)) * AboutPaintable__uget_charHeight(this)), AboutPaintable__uget_anchor(this))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(AboutPaintable__uget_developers(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71377 bool = true
_ = jfirst_N71377
            for {
                if (!jfirst_N71377) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71377 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_drawString_4__hSIII(l_graphics, jr_aget(AboutPaintable__uget_developers(this), l_index), ji(l_halfWidth - jr_aget(AboutPaintable__uget_developersBeginWidth(this), l_index)), ji((ji(ji(5 + l_infoSize) + l_index)) * AboutPaintable__uget_charHeight(this)), AboutPaintable__uget_anchor(this))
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

