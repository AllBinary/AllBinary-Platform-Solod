// Generated Code Do Not Modify
// jpackage org.allbinary.game.displayable.canvas

// jclass NullDisplayable extends Canvas
// jfield NullDisplayable baseGameStatistics
var NullDisplayable__sinit int64 = 0
var NullDisplayable__sv_SINGLETON int64 = 0
func NullDisplayable__sget_SINGLETON() int64 {
    NullDisplayable__clinit()
    return NullDisplayable__sv_SINGLETON
    return 0
}
func NullDisplayable__sset_SINGLETON(v int64) int64 {
    NullDisplayable__clinit()
    NullDisplayable__sv_SINGLETON = v
    return v
    return 0
}
func NullDisplayable__clinit() int64 {
    if (NullDisplayable__sinit != 0) {
        return 0
    }
    NullDisplayable__sinit = 1
    Canvas__clinit()
    NullDisplayable__sv_SINGLETON = NullDisplayable__new_0()
    return 0
    return 0
}
func NullDisplayable__initFields(this int64) int64 {
    NullDisplayable__uset_baseGameStatistics(this, GameStatisticsFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func NullDisplayable__s_getInstance_0() int64 {
    NullDisplayable__clinit()
        return NullDisplayable__sget_SINGLETON()
    return 0
    return 0
}
func NullDisplayable__init_0(this int64) int64 {
    Canvas__init_0(this)
    if (jexc != 0) {
        return 0
    }
    NullDisplayable__initFields(this)
    return 0
    return 0
}
func NullDisplayable__new_0() int64 {
    NullDisplayable__clinit()
    var this int64 = jnew(jcid_NullDisplayable, jsize_NullDisplayable)
    _ = this
    NullDisplayable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullDisplayable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_nextRefresh_0(NullDisplayable__uget_baseGameStatistics(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

