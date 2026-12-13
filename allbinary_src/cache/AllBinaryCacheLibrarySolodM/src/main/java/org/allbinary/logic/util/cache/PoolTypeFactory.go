// Generated Code Do Not Modify
// jpackage org.allbinary.logic.util.cache

// jclass PoolTypeFactory extends Object
// jfield PoolTypeFactory VECTOR_POOL
var PoolTypeFactory__sinit int64 = 0
var PoolTypeFactory__sv_instance int64 = 0
func PoolTypeFactory__sget_instance() int64 {
    PoolTypeFactory__clinit()
    return PoolTypeFactory__sv_instance
    return 0
}
func PoolTypeFactory__sset_instance(v int64) int64 {
    PoolTypeFactory__clinit()
    PoolTypeFactory__sv_instance = v
    return v
    return 0
}
func PoolTypeFactory__clinit() int64 {
    if (PoolTypeFactory__sinit != 0) {
        return 0
    }
    PoolTypeFactory__sinit = 1
    Object__clinit()
    PoolTypeFactory__sv_instance = PoolTypeFactory__new_0()
    return 0
    return 0
}
func PoolTypeFactory__initFields(this int64) int64 {
    PoolTypeFactory__uset_VECTOR_POOL(this, PoolType__new_1(jgetf_NO_CACHE(CacheTypeFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PoolTypeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PoolTypeFactory__initFields(this)
    return 0
}
func PoolTypeFactory__new_0() int64 {
    PoolTypeFactory__clinit()
    var this int64 = jnew(jcid_PoolTypeFactory, jsize_PoolTypeFactory)
    _ = this
    PoolTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PoolTypeFactory__s_getInstance_0() int64 {
    PoolTypeFactory__clinit()
        return PoolTypeFactory__sget_instance()
    return 0
    return 0
}

