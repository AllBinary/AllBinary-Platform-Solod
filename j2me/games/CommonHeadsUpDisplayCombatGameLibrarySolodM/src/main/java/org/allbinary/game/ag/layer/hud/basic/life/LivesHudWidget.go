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
// jpackage org.allbinary.game.ag.layer.hud.basic.life

// jclass LivesHudWidget extends BasicHud implements PaintableInterface
// jfield LivesHudWidget lifeInterface xArray animationInterface
var LivesHudWidget__sinit int64 = 0
func LivesHudWidget__clinit() int64 {
    if (LivesHudWidget__sinit != 0) {
        return 0
    }
    LivesHudWidget__sinit = 1
    BasicHud__clinit()
    return 0
    return 0
}
func LivesHudWidget__initFields(this int64) int64 {
    return 0
    return 0
}
func LivesHudWidget__init_4(this int64, p_animationInterface int64, p_lifeInterface int64, p_location int64, p_direction int64) int64 {
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
    var l_lifeInterface int64 = p_lifeInterface
    _ = l_lifeInterface
    var l_location int64 = p_location
    _ = l_location
    var l_direction int64 = p_direction
    _ = l_direction
        BasicHud__init_4(this, l_location, l_direction, 2, jgetf_WHITE(BasicColorFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        LivesHudWidget__initFields(this)
        LivesHudWidget__uset_lifeInterface(this, l_lifeInterface)
        var l_size int64 = jm_getMaxlives_0(jm_getLifeInterface_0(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        LivesHudWidget__uset_xArray(this, jr_newArray(l_size))
        if (jexc != 0) {
    return 0
    }
        LivesHudWidget__uset_animationInterface(this, l_animationInterface)
        LivesHudWidget__uset_updateMaxWidth(this, ji(jm_getMaxlives_0(LivesHudWidget__uget_lifeInterface(this)) * 16))
        if (jexc != 0) {
    return 0
    }
        LivesHudWidget__uset_updateMaxHeight(this, 16)
    return 0
    return 0
}
func LivesHudWidget__new_4(p_animationInterface int64, p_lifeInterface int64, p_location int64, p_direction int64) int64 {
    LivesHudWidget__clinit()
    var this int64 = jnew(jcid_LivesHudWidget, jsize_LivesHudWidget)
    _ = this
    LivesHudWidget__init_4(this, p_animationInterface, p_lifeInterface, p_location, p_direction)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LivesHudWidget__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        BasicHud__m_updateMeasurement_1__hO__xGraphics(this, l_graphics)
        if (jexc != 0) {
    return 0
    }
        var l_maxLives int64 = jm_getMaxlives_0(jm_getLifeInterface_0(this))
        _ = l_maxLives
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69809 bool = true
_ = jfirst_N69809
            for {
                if (!jfirst_N69809) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69809 = false
                if (!jt(jb(l_index < l_maxLives))) {
                    break
                }
            jr_aset(LivesHudWidget__uget_xArray(this), l_index, ji(jm_getX_0(this) + (ji(l_index * 16))))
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
func LivesHudWidget__m_onDisplayChangeEvent_1__pO(this int64, p_displayChangeEvent int64) int64 {
    var l_displayChangeEvent int64 = p_displayChangeEvent
    _ = l_displayChangeEvent
        BasicHud__m_onDisplayChangeEvent_1__hO__xDisplayChangeEvent(this, l_displayChangeEvent)
        if (jexc != 0) {
    return 0
    }
        LivesHudWidget__uset_myFontProcessor(this, LivesHudWidget__uget_updateMyFontProcessor(this))
    return 0
    return 0
}
func LivesHudWidget__m_setX_1__pI(this int64, p_x int64) int64 {
    var l_x int64 = p_x
    _ = l_x
        BasicHud__m_setX_1__hI(this, l_x)
        if (jexc != 0) {
    return 0
    }
        LivesHudWidget__uset_myFontProcessor(this, LivesHudWidget__uget_updateMyFontProcessor(this))
    return 0
    return 0
}
func LivesHudWidget__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_process_1__hO__xGraphics(LivesHudWidget__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = jm_get_0(jm_getLifeInterface_0(this))
        _ = l_index
            var jfirst_N70275 bool = true
_ = jfirst_N70275
            for {
                jfirst_N70275 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            jm_paintXY_3__hOII__xGraphics_int_int(LivesHudWidget__uget_animationInterface(this), l_graphics, jr_aget(LivesHudWidget__uget_xArray(this), l_index), jm_getY_0(this))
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
func LivesHudWidget__m_paintThreed_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}
func LivesHudWidget__m_getLifeInterface_0(this int64) int64 {
        return LivesHudWidget__uget_lifeInterface(this)
    return 0
    return 0
}

