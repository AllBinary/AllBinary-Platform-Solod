// Generated Code Do Not Modify
// jpackage org.allbinary.game.input.analog

// jclass AnalogLocationInput extends Object
// jfield AnalogLocationInput playerId customGPoint rz rightTrigger leftTrigger
var AnalogLocationInput__sinit int64 = 0
var AnalogLocationInput__sv_NULL_ANALOG_LOCATION_INPUT int64 = 0
func AnalogLocationInput__sget_NULL_ANALOG_LOCATION_INPUT() int64 {
    AnalogLocationInput__clinit()
    return AnalogLocationInput__sv_NULL_ANALOG_LOCATION_INPUT
    return 0
}
func AnalogLocationInput__sset_NULL_ANALOG_LOCATION_INPUT(v int64) int64 {
    AnalogLocationInput__clinit()
    AnalogLocationInput__sv_NULL_ANALOG_LOCATION_INPUT = v
    return v
    return 0
}
func AnalogLocationInput__clinit() int64 {
    if (AnalogLocationInput__sinit != 0) {
        return 0
    }
    AnalogLocationInput__sinit = 1
    Object__clinit()
    AnalogLocationInput__sv_NULL_ANALOG_LOCATION_INPUT = AnalogLocationInput__new_1((-1))
    return 0
    return 0
}
func AnalogLocationInput__initFields(this int64) int64 {
    return 0
    return 0
}
func AnalogLocationInput__init_1(this int64, p_playerId int64) int64 {
    var l_playerId int64 = p_playerId
    _ = l_playerId
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AnalogLocationInput__initFields(this)
        AnalogLocationInput__uset_playerId(this, l_playerId)
        AnalogLocationInput__uset_customGPoint(this, CustomGPoint__new_3(0, 0, 0))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AnalogLocationInput__new_1(p_playerId int64) int64 {
    AnalogLocationInput__clinit()
    var this int64 = jnew(jcid_AnalogLocationInput, jsize_AnalogLocationInput)
    _ = this
    AnalogLocationInput__init_1(this, p_playerId)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AnalogLocationInput__m_getPlayerId_0(this int64) int64 {
        return AnalogLocationInput__uget_playerId(this)
    return 0
    return 0
}
func AnalogLocationInput__m_getCustomGPoint_0(this int64) int64 {
        return AnalogLocationInput__uget_customGPoint(this)
    return 0
    return 0
}
func AnalogLocationInput__m_getRz_0(this int64) int64 {
        return AnalogLocationInput__uget_rz(this)
    return 0
    return 0
}
func AnalogLocationInput__m_setRz_1__pI(this int64, p_rz int64) int64 {
    var l_rz int64 = p_rz
    _ = l_rz
        AnalogLocationInput__uset_rz(this, l_rz)
    return 0
    return 0
}
func AnalogLocationInput__m_getRightTrigger_0(this int64) int64 {
        return AnalogLocationInput__uget_rightTrigger(this)
    return 0
    return 0
}
func AnalogLocationInput__m_setRightTrigger_1__pI(this int64, p_rightTrigger int64) int64 {
    var l_rightTrigger int64 = p_rightTrigger
    _ = l_rightTrigger
        AnalogLocationInput__uset_rightTrigger(this, l_rightTrigger)
    return 0
    return 0
}
func AnalogLocationInput__m_getLeftTrigger_0(this int64) int64 {
        return AnalogLocationInput__uget_leftTrigger(this)
    return 0
    return 0
}
func AnalogLocationInput__m_setLeftTrigger_1__pI(this int64, p_leftTrigger int64) int64 {
    var l_leftTrigger int64 = p_leftTrigger
    _ = l_leftTrigger
        AnalogLocationInput__uset_leftTrigger(this, l_leftTrigger)
    return 0
    return 0
}

