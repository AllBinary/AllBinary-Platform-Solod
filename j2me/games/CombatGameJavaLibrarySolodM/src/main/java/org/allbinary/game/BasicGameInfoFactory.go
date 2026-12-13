// Generated Code Do Not Modify
// jpackage org.allbinary.game

// jclass BasicGameInfoFactory extends Object
// jfield BasicGameInfoFactory currentReleaseIndex currentDestroyIndex total
var BasicGameInfoFactory__sinit int64 = 0
var BasicGameInfoFactory__sv_SINGLETON int64 = 0
func BasicGameInfoFactory__sget_SINGLETON() int64 {
    BasicGameInfoFactory__clinit()
    return BasicGameInfoFactory__sv_SINGLETON
    return 0
}
func BasicGameInfoFactory__sset_SINGLETON(v int64) int64 {
    BasicGameInfoFactory__clinit()
    BasicGameInfoFactory__sv_SINGLETON = v
    return v
    return 0
}
func BasicGameInfoFactory__clinit() int64 {
    if (BasicGameInfoFactory__sinit != 0) {
        return 0
    }
    BasicGameInfoFactory__sinit = 1
    Object__clinit()
    BasicGameInfoFactory__sv_SINGLETON = BasicGameInfoFactory__new_0()
    return 0
    return 0
}
func BasicGameInfoFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicGameInfoFactory__s_getInstance_0() int64 {
    BasicGameInfoFactory__clinit()
        return BasicGameInfoFactory__sget_SINGLETON()
    return 0
    return 0
}
func BasicGameInfoFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicGameInfoFactory__initFields(this)
    return 0
    return 0
}
func BasicGameInfoFactory__new_0() int64 {
    BasicGameInfoFactory__clinit()
    var this int64 = jnew(jcid_BasicGameInfoFactory, jsize_BasicGameInfoFactory)
    _ = this
    BasicGameInfoFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicGameInfoFactory__m_init_1__pI(this int64, p_total int64) int64 {
    var l_total int64 = p_total
    _ = l_total
        BasicGameInfoFactory__uset_currentReleaseIndex(this, 0)
        BasicGameInfoFactory__uset_currentDestroyIndex(this, 0)
        BasicGameInfoFactory__uset_total(this, l_total)
    return 0
    return 0
}
func BasicGameInfoFactory__m_isPeaked_0(this int64) int64 {
        if jt(jb(BasicGameInfoFactory__uget_currentDestroyIndex(this) >= BasicGameInfoFactory__uget_total(this))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func BasicGameInfoFactory__m_howManyLeft_0(this int64) int64 {
        return ji(BasicGameInfoFactory__uget_total(this) - BasicGameInfoFactory__uget_currentDestroyIndex(this))
    return 0
    return 0
}

