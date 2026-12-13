// 
// To change this license header, choose License Headers in Project Properties. 
// To change this template file, choose Tools | Templates 
// and open the template in the editor.  
// Generated Code Do Not Modify
// jpackage org.allbinary.input.motion.button

// jclass TouchButtonResource extends Object
// jfield TouchButtonResource RESOURCE HINT
var TouchButtonResource__sinit int64 = 0
func TouchButtonResource__clinit() int64 {
    if (TouchButtonResource__sinit != 0) {
        return 0
    }
    TouchButtonResource__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func TouchButtonResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonResource__init_2(this int64, p_resource int64, p_hint int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
    var l_hint int64 = p_hint
    _ = l_hint
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TouchButtonResource__initFields(this)
        TouchButtonResource__uset_RESOURCE(this, l_resource)
        TouchButtonResource__uset_HINT(this, l_hint)
    return 0
    return 0
}
func TouchButtonResource__new_2(p_resource int64, p_hint int64) int64 {
    TouchButtonResource__clinit()
    var this int64 = jnew(jcid_TouchButtonResource, jsize_TouchButtonResource)
    _ = this
    TouchButtonResource__init_2(this, p_resource, p_hint)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

