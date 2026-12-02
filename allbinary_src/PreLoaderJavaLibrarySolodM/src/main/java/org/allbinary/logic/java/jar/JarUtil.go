//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.java.jar
// jclass JarUtil extends Object
// jfield JarUtil jarURL
var JarUtil__sinit int64 = 0
func JarUtil__clinit() int64 {
	if (JarUtil__sinit != 0) {
		return 0
	}
	JarUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func JarUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func JarUtil__init_1(this int64, p_jarURL int64) int64 {
	var l_jarURL int64 = p_jarURL
	_ = l_jarURL
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	JarUtil__initFields(this)
	JarUtil__uset_jarURL(this, l_jarURL)
	return 0
	return 0
}
func JarUtil__new_1(p_jarURL int64) int64 {
	JarUtil__clinit()
	var this int64 = jnew(jcid_JarUtil, jsize_JarUtil)
	_ = this
	JarUtil__init_1(this, p_jarURL)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func JarUtil__m_show_0(this int64) int64 {
	var l_cache int64 = jr_newArray(1024)
	_ = l_cache
	if (jexc != 0) {
		return 0
	}
	for {
		var l_conn int64 = jm_openConnection_0(JarUtil__uget_jarURL(this))
		_ = l_conn
		if (jexc != 0) {
			break
		}
		var l_jis int64 = JarInputStream__new_1(jm_getInputStream_0(l_conn))
		_ = l_jis
		if (jexc != 0) {
			break
		}
		for jt(1) {
			var l_entry int64 = jm_getNextJarEntry_0(l_jis)
			_ = l_entry
			if (jexc != 0) {
				break
			}
			if jt(jb((l_entry != 0))) {
				if jt(jnot(jm_isDirectory_0(l_entry))) {
					var l_offset int64 = 0
					_ = l_offset
					var l_i int64 = 0
					_ = l_i
					for jt(jb(((jasg(&l_i, jm_read_3__hAII(l_jis, l_cache, l_offset, ji((jr_alen(l_cache) - l_offset))))) != ((-1))))) {
						l_offset = ji((l_offset + l_i))
						if jt(jb((l_offset >= jr_alen(l_cache)))) {
							var l_newcache int64 = jr_newArray(ji((jr_alen(l_cache) + 1024)))
							_ = l_newcache
							if (jexc != 0) {
								break
							}
							jr_arraycopy(l_cache, 0, l_newcache, 0, jr_alen(l_cache))
							if (jexc != 0) {
								break
							}
							l_cache = l_newcache
						}
					}
					if (jexc != 0) {
						break
					}
					var l_tmp int64 = jr_newArray(l_offset)
					_ = l_tmp
					if (jexc != 0) {
						break
					}
					jr_arraycopy(l_cache, 0, l_tmp, 0, l_offset)
					if (jexc != 0) {
						break
					}
					jr_println(jm_getName_0(l_entry))
					if (jexc != 0) {
						break
					}
				}
			} else {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_IOException))) {
		var l_ex int64 = jexc
		_ = l_ex
		jexc = 0
		jr_eprintln(jr_strOf(l_ex))
		if (jexc != 0) {
			return 0
		}
		jm_printStackTrace_0(l_ex)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func JarUtil__s_main_1__pA(p_args int64) int64 {
	JarUtil__clinit()
	var l_args int64 = p_args
	_ = l_args
	jm_show_0(JarUtil__new_1(URL__new_1(jr_literal(&jls_2e2f9e68d105, "file:///G:/mnt/bc/mydev/working/j2me/MiniSpaceWars/MiniSpaceWars/dist/MiniSpaceWars.jar"))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_2e2f9e68d105 int64 = 0

