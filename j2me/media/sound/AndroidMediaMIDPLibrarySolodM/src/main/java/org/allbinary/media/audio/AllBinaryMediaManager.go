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
// jpackage org.allbinary.media.audio
// jclass AllBinaryMediaManager extends Object
var AllBinaryMediaManager__sinit int64 = 0
var AllBinaryMediaManager__sv_THIS int64 = 0
func AllBinaryMediaManager__sget_THIS() int64 {
	AllBinaryMediaManager__clinit()
	return AllBinaryMediaManager__sv_THIS
	return 0
}
func AllBinaryMediaManager__sset_THIS(v int64) int64 {
	AllBinaryMediaManager__clinit()
	AllBinaryMediaManager__sv_THIS = v
	return v
	return 0
}
var AllBinaryMediaManager__sv_mostUsedTotal int64 = 0
func AllBinaryMediaManager__sget_mostUsedTotal() int64 {
	AllBinaryMediaManager__clinit()
	return AllBinaryMediaManager__sv_mostUsedTotal
	return 0
}
func AllBinaryMediaManager__sset_mostUsedTotal(v int64) int64 {
	AllBinaryMediaManager__clinit()
	AllBinaryMediaManager__sv_mostUsedTotal = v
	return v
	return 0
}
func AllBinaryMediaManager__clinit() int64 {
	if (AllBinaryMediaManager__sinit != 0) {
		return 0
	}
	AllBinaryMediaManager__sinit = 1
	Object__clinit()
	AllBinaryMediaManager__sv_THIS = jr_literal(&jls_d976dd11542d, "AllBinaryMediaManagerAndroid")
	AllBinaryMediaManager__sv_mostUsedTotal = 0
	return 0
	return 0
}
func AllBinaryMediaManager__initFields(this int64) int64 {
	return 0
	return 0
}
func AllBinaryMediaManager__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AllBinaryMediaManager__initFields(this)
	return 0
	return 0
}
func AllBinaryMediaManager__new_0() int64 {
	AllBinaryMediaManager__clinit()
	var this int64 = jnew(jcid_AllBinaryMediaManager, jsize_AllBinaryMediaManager)
	_ = this
	AllBinaryMediaManager__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AllBinaryMediaManager__s_isMuted_0() int64 {
	AllBinaryMediaManager__clinit()
	return 0
	return 0
	return 0
}
func AllBinaryMediaManager__s_setMuted_1__pZ(p_aMuted int64) int64 {
	AllBinaryMediaManager__clinit()
	var l_aMuted int64 = p_aMuted
	_ = l_aMuted
	return 0
	return 0
}
func AllBinaryMediaManager__s_update_0() int64 {
	AllBinaryMediaManager__clinit()
	return 1
	return 0
	return 0
}
func AllBinaryMediaManager__s_init_1__pO(p_soundsFactoryInterface int64) int64 {
	AllBinaryMediaManager__clinit()
	var l_soundsFactoryInterface int64 = p_soundsFactoryInterface
	_ = l_soundsFactoryInterface
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonString int64 = CommonStrings__s_getInstance_0()
	_ = l_commonString
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonString), AllBinaryMediaManager__sget_THIS(), jgetf_INIT(l_commonString))
	if (jexc != 0) {
		return 0
	}
	AllBinaryMediaManager__s_shutdown_1__hO(l_soundsFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	jm_addNormalPortion_2__hIS(ProgressCanvasFactory__s_getInstance_0(), 50, jr_literal(&jls_540d6356657f, "Media Manager"))
	if (jexc != 0) {
		return 0
	}
	jm_gc_0(TsUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	jm_init_0(Sounds__new_1(l_soundsFactoryInterface))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSSS(l_logUtil, jgetf_END(l_commonString), AllBinaryMediaManager__sget_THIS(), jgetf_INIT(l_commonString))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryMediaManager__s_shutdown_1__pO(p_soundsFactoryInterface int64) int64 {
	AllBinaryMediaManager__clinit()
	var l_soundsFactoryInterface int64 = p_soundsFactoryInterface
	_ = l_soundsFactoryInterface
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonString int64 = CommonStrings__s_getInstance_0()
	_ = l_commonString
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonString), AllBinaryMediaManager__sget_THIS(), jr_literal(&jls_a23a26c92826, "shutdown"))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isInitialized_0(l_soundsFactoryInterface)) {
		jm_stopAll_0(Sounds__new_1(l_soundsFactoryInterface))
		if (jexc != 0) {
			return 0
		}
		var l_soundInterfaceArray int64 = jm_getSoundInterfaceArray_0(l_soundsFactoryInterface)
		_ = l_soundInterfaceArray
		if (jexc != 0) {
			return 0
		}
		var l_player int64 = 0
		_ = l_player
		var l_player2 int64 = 0
		_ = l_player2
		var l_androidMediaPlayerWrapper int64 = 0
		_ = l_androidMediaPlayerWrapper
		{
			var l_i int64 = 0
			_ = l_i
			var jfirst_N76307 bool = true
			_ = jfirst_N76307
			for {
				if (!jfirst_N76307) {
					l_i = ji((l_i + 1))
				}
				jfirst_N76307 = false
				if (!jt(jb((l_i < jr_alen(l_soundInterfaceArray))))) {
					break
				}
				if jt(jb((jr_aget(l_soundInterfaceArray, l_i) != 0))) {
					l_player = jm_getPlayerP_0(jr_aget(l_soundInterfaceArray, l_i))
					if (jexc != 0) {
						break
					}
					if jt(jb((l_player != 0))) {
						l_player2 = jm_getPlayerP_0((l_player))
						if (jexc != 0) {
							break
						}
						if jt(jb(jisa(jclass(l_player2), jcid_AndroidMediaPlayerWrapper))) {
							l_androidMediaPlayerWrapper = l_player2
							jm_waitForMediaPlayer_1__hU(MediaPlayerUtil__s_getInstance_0(), jm_getMediaPlayer_0(l_androidMediaPlayerWrapper))
							if (jexc != 0) {
								break
							}
						} else {
							jthrow(Exception__new_1(jr_concat(jr_literal(&jls_cb3b60cd71fe, "Unknown Property Player: "), jr_classNameOf(l_player))))
							if (jexc != 0) {
								break
							}
						}
					}
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
		jm_closeAll_0(Sounds__new_1(l_soundsFactoryInterface))
		if (jexc != 0) {
			return 0
		}
		jm_gc_0(TsUtil__s_getInstance_0())
		if (jexc != 0) {
			return 0
		}
		jm_setInitialized_1__hZ(l_soundsFactoryInterface, 0)
		if (jexc != 0) {
			return 0
		}
		AllBinaryMediaManager__sset_mostUsedTotal(0)
	}
	jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonString), AllBinaryMediaManager__sget_THIS(), jr_literal(&jls_a23a26c92826, "shutdown"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryMediaManager__s_createPlayer_1__pS(p_resource int64) int64 {
	AllBinaryMediaManager__clinit()
	var l_resource int64 = p_resource
	_ = l_resource
	AllBinaryMediaManager__sset_mostUsedTotal(ji((AllBinaryMediaManager__sget_mostUsedTotal() + 1)))
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_SOUND(GameFeatureFactory__s_getInstance_0()))) {
		for {
			return AndroidMediaPlayerWrapper__new_1(l_resource)
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_Exception))) {
			var l_e int64 = jexc
			_ = l_e
			jexc = 0
			jm_put_4__hSSSU(l_logUtil, jr_concat(jr_concat(jr_literal(&jls_e29c005b247c, "Could not create AndroidMediaPlayerWrapper using NoPlayer at "), jgetf_TOTAL_LABEL(CommonLabels__s_getInstance_0())), jr_strOfLong(AllBinaryMediaManager__sget_mostUsedTotal())), AllBinaryMediaManager__sget_THIS(), jr_literal(&jls_ac36055dffb0, "createPlayer"), l_e)
			if (jexc != 0) {
				return 0
			}
			return NoPlayer__sget_NO_PLAYER()
		}
		if (jexc != 0) {
			return 0
		}
	} else {
		return NoPlayer__sget_NO_PLAYER()
	}
	return 0
	return 0
}
func AllBinaryMediaManager__s_createPlayerFromInputStream_2__pOS(p_stream int64, p_type int64) int64 {
	AllBinaryMediaManager__clinit()
	var l_stream int64 = p_stream
	_ = l_stream
	var l_type int64 = p_type
	_ = l_type
	jthrow(MediaException__new_1(jr_literal(&jls_032d1ad6ca61, "No Input Stream Player")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryMediaManager__s_playTone_3__pIII(p_frequency int64, p_time int64, p_volume int64) int64 {
	AllBinaryMediaManager__clinit()
	var l_frequency int64 = p_frequency
	_ = l_frequency
	var l_time int64 = p_time
	_ = l_time
	var l_volume int64 = p_volume
	_ = l_volume
	jthrow(MediaException__new_1(jr_literal(&jls_4aaaf82dd92b, "No Tone Player")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryMediaManager__s_isInitialized_0() int64 {
	AllBinaryMediaManager__clinit()
	return 1
	return 0
	return 0
}
var jls_d976dd11542d int64 = 0
var jls_540d6356657f int64 = 0
var jls_a23a26c92826 int64 = 0
var jls_cb3b60cd71fe int64 = 0
var jls_e29c005b247c int64 = 0
var jls_ac36055dffb0 int64 = 0
var jls_032d1ad6ca61 int64 = 0
var jls_4aaaf82dd92b int64 = 0

