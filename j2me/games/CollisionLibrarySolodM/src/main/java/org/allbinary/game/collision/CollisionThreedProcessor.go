// Generated Code Do Not Modify
// jpackage org.allbinary.game.collision

// jclass CollisionThreedProcessor extends CollisionProcessor
var CollisionThreedProcessor__sinit int64 = 0
func CollisionThreedProcessor__clinit() int64 {
    if (CollisionThreedProcessor__sinit != 0) {
        return 0
    }
    CollisionThreedProcessor__sinit = 1
    CollisionProcessor__clinit()
    return 0
    return 0
}
func CollisionThreedProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func CollisionThreedProcessor__init_0(this int64) int64 {
    CollisionProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CollisionThreedProcessor__initFields(this)
    return 0
}
func CollisionThreedProcessor__new_0() int64 {
    CollisionThreedProcessor__clinit()
    var this int64 = jnew(jcid_CollisionThreedProcessor, jsize_CollisionThreedProcessor)
    _ = this
    CollisionThreedProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollisionThreedProcessor__m_isCollision_2__pOO(this int64, p_myLayer int64, p_myLayer2 int64) int64 {
    var l_myLayer int64 = p_myLayer
    _ = l_myLayer
    var l_myLayer2 int64 = p_myLayer2
    _ = l_myLayer2
        if jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jm_getXP_0(l_myLayer2) >= jm_getX2_0(l_myLayer))) || jt(jb(jm_getYP_0(l_myLayer2) >= jm_getY2_0(l_myLayer))))) || jt(jb(jm_getX2_0(l_myLayer2) <= jm_getXP_0(l_myLayer))))) || jt(jb(jm_getY2_0(l_myLayer2) <= jm_getYP_0(l_myLayer))))) || jt(jb(jm_getZP_0(l_myLayer2) < jm_getZ2_0(l_myLayer))))) || jt(jb(jm_getZ2_0(l_myLayer2) > jm_getZP_0(l_myLayer))))) {
            return 0
        } else {
            return 1
        }
    return 0
    return 0
}

