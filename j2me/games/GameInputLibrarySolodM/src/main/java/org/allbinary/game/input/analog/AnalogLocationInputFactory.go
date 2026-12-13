// Generated Code Do Not Modify
// jpackage org.allbinary.game.input.analog

// jclass AnalogLocationInputFactory extends Object
// jfield AnalogLocationInputFactory list
var AnalogLocationInputFactory__sinit int64 = 0
var AnalogLocationInputFactory__sv_instance int64 = 0
func AnalogLocationInputFactory__sget_instance() int64 {
    AnalogLocationInputFactory__clinit()
    return AnalogLocationInputFactory__sv_instance
    return 0
}
func AnalogLocationInputFactory__sset_instance(v int64) int64 {
    AnalogLocationInputFactory__clinit()
    AnalogLocationInputFactory__sv_instance = v
    return v
    return 0
}
func AnalogLocationInputFactory__clinit() int64 {
    if (AnalogLocationInputFactory__sinit != 0) {
        return 0
    }
    AnalogLocationInputFactory__sinit = 1
    Object__clinit()
    AnalogLocationInputFactory__sv_instance = AnalogLocationInputFactory__new_0()
    return 0
    return 0
}
func AnalogLocationInputFactory__initFields(this int64) int64 {
    AnalogLocationInputFactory__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AnalogLocationInputFactory__s_getInstance_0() int64 {
    AnalogLocationInputFactory__clinit()
        return AnalogLocationInputFactory__sget_instance()
    return 0
    return 0
}
func AnalogLocationInputFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AnalogLocationInputFactory__initFields(this)
    return 0
    return 0
}
func AnalogLocationInputFactory__new_0() int64 {
    AnalogLocationInputFactory__clinit()
    var this int64 = jnew(jcid_AnalogLocationInputFactory, jsize_AnalogLocationInputFactory)
    _ = this
    AnalogLocationInputFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AnalogLocationInputFactory__m_addPlayer_1__pI(this int64, p_playerInputId int64) int64 {
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        var l_analogLocationInput int64 = AnalogLocationInput__sget_NULL_ANALOG_LOCATION_INPUT()
        _ = l_analogLocationInput
        if jt(jb(l_playerInputId < jm_size_0(AnalogLocationInputFactory__uget_list(this)))) {
            l_analogLocationInput = jm_get_1__hI(AnalogLocationInputFactory__uget_list(this), l_playerInputId)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(l_analogLocationInput == AnalogLocationInput__sget_NULL_ANALOG_LOCATION_INPUT())) {
            l_analogLocationInput = AnalogLocationInput__new_1(l_playerInputId)
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO__xAnalogLocationInput(AnalogLocationInputFactory__uget_list(this), l_analogLocationInput)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func AnalogLocationInputFactory__m_getInstanceForPlayer_1__pI(this int64, p_playerInputId int64) int64 {
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        return jm_get_1__hI(AnalogLocationInputFactory__uget_list(this), l_playerInputId)
    return 0
    return 0
}
func AnalogLocationInputFactory__m_getList_0(this int64) int64 {
        return AnalogLocationInputFactory__uget_list(this)
    return 0
    return 0
}

