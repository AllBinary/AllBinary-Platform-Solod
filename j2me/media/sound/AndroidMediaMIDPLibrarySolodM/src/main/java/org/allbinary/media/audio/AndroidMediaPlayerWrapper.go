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
// jclass AndroidMediaPlayerWrapper extends BasicPlayer
// jfield AndroidMediaPlayerWrapper logUtil mediaPlayer
var AndroidMediaPlayerWrapper__sinit int64 = 0
var AndroidMediaPlayerWrapper__sv_NULL_ANDROID_MEDIA_PLAYER_WRAPPER int64 = 0
func AndroidMediaPlayerWrapper__sget_NULL_ANDROID_MEDIA_PLAYER_WRAPPER() int64 {
	AndroidMediaPlayerWrapper__clinit()
	return AndroidMediaPlayerWrapper__sv_NULL_ANDROID_MEDIA_PLAYER_WRAPPER
	return 0
}
func AndroidMediaPlayerWrapper__sset_NULL_ANDROID_MEDIA_PLAYER_WRAPPER(v int64) int64 {
	AndroidMediaPlayerWrapper__clinit()
	AndroidMediaPlayerWrapper__sv_NULL_ANDROID_MEDIA_PLAYER_WRAPPER = v
	return v
	return 0
}
func AndroidMediaPlayerWrapper__clinit() int64 {
	if (AndroidMediaPlayerWrapper__sinit != 0) {
		return 0
	}
	AndroidMediaPlayerWrapper__sinit = 1
	BasicPlayer__clinit()
	AndroidMediaPlayerWrapper__sv_NULL_ANDROID_MEDIA_PLAYER_WRAPPER = AndroidMediaPlayerWrapper__s_createPlayerWrapper_0()
	return 0
	return 0
}
func AndroidMediaPlayerWrapper__initFields(this int64) int64 {
	AndroidMediaPlayerWrapper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapper__uset_mediaPlayer(this, NullAndroidCanvas__sget_NULL_MEDIA_PLAYER())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapper__s_createPlayerWrapper_0() int64 {
	AndroidMediaPlayerWrapper__clinit()
	for {
		return AndroidMediaPlayerWrapper__new_1(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(RuntimeException__new_0())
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
func AndroidMediaPlayerWrapper__init_1(this int64, p_resource int64) int64 {
	var l_resource int64 = p_resource
	_ = l_resource
	BasicPlayer__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidMediaPlayerWrapper__initFields(this)
	for {
		if jt(jb((l_resource == jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))) {
		} else {
			var l_resourceUtil int64 = ResourceUtil__s_getInstance_0()
			_ = l_resourceUtil
			if (jexc != 0) {
				break
			}
			var l_mediaPlayer int64 = MediaPlayer__s_create_2__hUI(jm_getContext_0(l_resourceUtil), jm_intValue_0(jm_getResourceId_1__hS(l_resourceUtil, l_resource)))
			_ = l_mediaPlayer
			if (jexc != 0) {
				break
			}
			if jt(jb((l_mediaPlayer == 0))) {
				jthrow(Exception__new_1(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_43fe1af2e69a, "Failed to create media player for: ")), l_resource), jr_literal(&jls_f07020678ae4, " with id: ")), jm_toString_0(jm_getResourceId_1__hS(l_resourceUtil, l_resource))))))
				if (jexc != 0) {
					break
				}
			}
			jm_setMediaPlayer_1__hO(this, l_mediaPlayer)
			if (jexc != 0) {
				break
			}
			jm_setLooping_1__hZ(AndroidMediaPlayerWrapper__uget_mediaPlayer(this), 0)
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AndroidMediaPlayerWrapper__uget_logUtil(this), jr_concat(jgetf_EXCEPTION_LABEL(AndroidMediaPlayerWrapper__uget_commonStrings(this)), l_resource), this, jgetf_CONSTRUCTOR(AndroidMediaPlayerWrapper__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
		jthrow(l_e)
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
func AndroidMediaPlayerWrapper__new_1(p_resource int64) int64 {
	AndroidMediaPlayerWrapper__clinit()
	var this int64 = jnew(jcid_AndroidMediaPlayerWrapper, jsize_AndroidMediaPlayerWrapper)
	_ = this
	AndroidMediaPlayerWrapper__init_1(this, p_resource)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidMediaPlayerWrapper__m_setLoopCount_1__pI(this int64, p_count int64) int64 {
	var l_count int64 = p_count
	_ = l_count
	BasicPlayer__m_setLoopCount_1__hI(this, l_count)
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((AndroidMediaPlayerWrapper__uget_mediaPlayer(this) != NullAndroidCanvas__sget_NULL_MEDIA_PLAYER()))) && jt(jb((AndroidMediaPlayerWrapper__uget_mediaPlayer(this) != 0)))))) {
		if jt(jb((l_count == 0))) {
			jm_setLooping_1__hZ(AndroidMediaPlayerWrapper__uget_mediaPlayer(this), 0)
			if (jexc != 0) {
				return 0
			}
		} else {
		}
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapper__m_addPlayerListener_1__pO(this int64, p_playerListener int64) int64 {
	var l_playerListener int64 = p_playerListener
	_ = l_playerListener
	BasicPlayer__m_addPlayerListener_1__hO(this, l_playerListener)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapper__m_removePlayerListener_1__pO(this int64, p_playerListener int64) int64 {
	var l_playerListener int64 = p_playerListener
	_ = l_playerListener
	BasicPlayer__m_removePlayerListener_1__hO(this, l_playerListener)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapper__m_getState_0(this int64) int64 {
	if jt(jm_isPlaying_0(AndroidMediaPlayerWrapper__uget_mediaPlayer(this))) {
		return Player__sget_STARTED()
	} else {
		return Player__sget_PREFETCHED()
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapper__m_close_0(this int64) int64 {
	for {
		jm_release_0(AndroidMediaPlayerWrapper__uget_mediaPlayer(this))
		if (jexc != 0) {
			break
		}
		AndroidMediaPlayerWrapper__uset_mediaPlayer(this, NullAndroidCanvas__sget_NULL_MEDIA_PLAYER())
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AndroidMediaPlayerWrapper__uget_logUtil(this), jgetf_EXCEPTION(AndroidMediaPlayerWrapper__uget_commonStrings(this)), this, jgetf_CLOSE(AndroidMediaPlayerWrapper__uget_commonStrings(this)), l_e)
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
func AndroidMediaPlayerWrapper__m_start_0(this int64) int64 {
	for {
		if jt(jm_isPlaying_0(AndroidMediaPlayerWrapper__uget_mediaPlayer(this))) {
			jm_pause_0(AndroidMediaPlayerWrapper__uget_mediaPlayer(this))
			if (jexc != 0) {
				break
			}
			jm_seekTo_1__hI(AndroidMediaPlayerWrapper__uget_mediaPlayer(this), 0)
			if (jexc != 0) {
				break
			}
		}
		jm_start_0(AndroidMediaPlayerWrapper__uget_mediaPlayer(this))
		if (jexc != 0) {
			break
		}
		BasicPlayer__m_start_0(this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AndroidMediaPlayerWrapper__uget_logUtil(this), jgetf_EXCEPTION(AndroidMediaPlayerWrapper__uget_commonStrings(this)), this, jgetf_START_METHOD_NAME(AndroidMediaPlayerWrapper__uget_commonStrings(this)), l_e)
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
func AndroidMediaPlayerWrapper__m_stop_0(this int64) int64 {
	for {
		jm_stop_0(AndroidMediaPlayerWrapper__uget_mediaPlayer(this))
		if (jexc != 0) {
			break
		}
		jm_prepare_0(AndroidMediaPlayerWrapper__uget_mediaPlayer(this))
		if (jexc != 0) {
			break
		}
		BasicPlayer__m_stop_0(this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AndroidMediaPlayerWrapper__uget_logUtil(this), jgetf_EXCEPTION(AndroidMediaPlayerWrapper__uget_commonStrings(this)), this, jr_literal(&jls_bd87fd30e3ab, "stop"), l_e)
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
func AndroidMediaPlayerWrapper__m_update_1__pS(this int64, p_event int64) int64 {
	var l_event int64 = p_event
	_ = l_event
	jm_putF_3__hSOS(AndroidMediaPlayerWrapper__uget_logUtil(this), jr_concat(jr_literal(&jls_b463404106de, "LineEvent: "), l_event), this, jgetf_UPDATE(AndroidMediaPlayerWrapper__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(AndroidMediaPlayerWrapper__uget_listenersList(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N75437 bool = true
		_ = jfirst_N75437
		for {
			if (!jfirst_N75437) {
				l_index = ji((l_index + 1))
			}
			jfirst_N75437 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_listener int64 = jr_aget(jgetf_objectArray(AndroidMediaPlayerWrapper__uget_listenersList(this)), l_index)
			_ = l_listener
			if (jexc != 0) {
				break
			}
			jm_playerUpdate_3__hOSU(l_listener, this, l_event, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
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
func AndroidMediaPlayerWrapper__m_setVolume_2__pII(this int64, p_leftVolume int64, p_rightVolume int64) int64 {
	var l_leftVolume int64 = p_leftVolume
	_ = l_leftVolume
	var l_rightVolume int64 = p_rightVolume
	_ = l_rightVolume
	jm_setVolume_2__hDD(AndroidMediaPlayerWrapper__uget_mediaPlayer(this), jd2f(jd((jf((jd2f(jl2d(l_leftVolume)))) / jf(jd(100.0))))), jd2f(jd((jf((jd2f(jl2d(l_rightVolume)))) / jf(jd(100.0))))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidMediaPlayerWrapper__m_getDuration_0(this int64) int64 {
	return jm_getDuration_0(AndroidMediaPlayerWrapper__uget_mediaPlayer(this))
	return 0
	return 0
}
func AndroidMediaPlayerWrapper__m_setMediaPlayer_1__pO(this int64, p_mediaPlayer int64) int64 {
	var l_mediaPlayer int64 = p_mediaPlayer
	_ = l_mediaPlayer
	AndroidMediaPlayerWrapper__uset_mediaPlayer(this, l_mediaPlayer)
	return 0
	return 0
}
func AndroidMediaPlayerWrapper__m_getMediaPlayer_0(this int64) int64 {
	return AndroidMediaPlayerWrapper__uget_mediaPlayer(this)
	return 0
	return 0
}
var jls_43fe1af2e69a int64 = 0
var jls_f07020678ae4 int64 = 0
var jls_bd87fd30e3ab int64 = 0
var jls_b463404106de int64 = 0

