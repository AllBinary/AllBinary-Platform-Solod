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
// jpackage org.allbinary.media.image
// jclass MirrorImageUtil extends Object
// jfield MirrorImageUtil logUtil imageUtil
var MirrorImageUtil__sinit int64 = 0
var MirrorImageUtil__sv_instance int64 = 0
func MirrorImageUtil__sget_instance() int64 {
	MirrorImageUtil__clinit()
	return MirrorImageUtil__sv_instance
	return 0
}
func MirrorImageUtil__sset_instance(v int64) int64 {
	MirrorImageUtil__clinit()
	MirrorImageUtil__sv_instance = v
	return v
	return 0
}
func MirrorImageUtil__clinit() int64 {
	if (MirrorImageUtil__sinit != 0) {
		return 0
	}
	MirrorImageUtil__sinit = 1
	Object__clinit()
	MirrorImageUtil__sv_instance = MirrorImageUtil__new_0()
	return 0
	return 0
}
func MirrorImageUtil__initFields(this int64) int64 {
	MirrorImageUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MirrorImageUtil__uset_imageUtil(this, ImageUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MirrorImageUtil__s_getInstance_0() int64 {
	MirrorImageUtil__clinit()
	return MirrorImageUtil__sget_instance()
	return 0
	return 0
}
func MirrorImageUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MirrorImageUtil__initFields(this)
	return 0
	return 0
}
func MirrorImageUtil__new_0() int64 {
	MirrorImageUtil__clinit()
	var this int64 = jnew(jcid_MirrorImageUtil, jsize_MirrorImageUtil)
	_ = this
	MirrorImageUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MirrorImageUtil__m_getImage_3__pOZZ(this int64, p_bufferedImage int64, p_verticle int64, p_horizontal int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_verticle int64 = p_verticle
	_ = l_verticle
	var l_horizontal int64 = p_horizontal
	_ = l_horizontal
	jm_putF_3__hSOS(MirrorImageUtil__uget_logUtil(this), jr_literal(&jls_86170c957bd7, "Starting"), this, jr_literal(&jls_ec437a5c98b1, "getImage"))
	if (jexc != 0) {
		return 0
	}
	var l_newBufferedImage int64 = jm_create_2__hUU(MirrorImageUtil__uget_imageUtil(this), jm_getWidth_1__hN(l_bufferedImage, 0), jm_getHeight_1__hN(l_bufferedImage, 0))
	_ = l_newBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_g int64 = jm_createGraphics_0(l_newBufferedImage)
	_ = l_g
	if (jexc != 0) {
		return 0
	}
	if jt(l_verticle) {
		var l_tx int64 = AffineTransform__s_getScaleInstance_2__hII(1, ((-1)))
		_ = l_tx
		if (jexc != 0) {
			return 0
		}
		jm_translate_2__hIU(l_tx, 0, ji((0 - jm_getHeight_1__hN(l_bufferedImage, 0))))
		if (jexc != 0) {
			return 0
		}
		var l_op int64 = AffineTransformOp__new_2(l_tx, AffineTransformOp__sget_TYPE_NEAREST_NEIGHBOR())
		_ = l_op
		if (jexc != 0) {
			return 0
		}
		l_bufferedImage = jm_filter_2__hON(l_op, l_bufferedImage, 0)
		if (jexc != 0) {
			return 0
		}
	}
	if jt(l_horizontal) {
		var l_tx int64 = AffineTransform__s_getScaleInstance_2__hII(((-1)), 1)
		_ = l_tx
		if (jexc != 0) {
			return 0
		}
		jm_translate_2__hUI(l_tx, ji((0 - jm_getWidth_1__hN(l_bufferedImage, 0))), 0)
		if (jexc != 0) {
			return 0
		}
		var l_op int64 = AffineTransformOp__new_2(l_tx, AffineTransformOp__sget_TYPE_NEAREST_NEIGHBOR())
		_ = l_op
		if (jexc != 0) {
			return 0
		}
		l_bufferedImage = jm_filter_2__hON(l_op, l_bufferedImage, 0)
		if (jexc != 0) {
			return 0
		}
	}
	jm_drawImage_6__hOIIUUN(l_g, l_bufferedImage, 0, 0, jm_getWidth_1__hN(l_bufferedImage, 0), jm_getHeight_1__hN(l_bufferedImage, 0), 0)
	if (jexc != 0) {
		return 0
	}
	jm_dispose_0(l_g)
	if (jexc != 0) {
		return 0
	}
	return l_newBufferedImage
	return 0
	return 0
}
func MirrorImageUtil__m_getImages_3__pOZZ(this int64, p_bufferedImage int64, p_verticle int64, p_horizontal int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_verticle int64 = p_verticle
	_ = l_verticle
	var l_horizontal int64 = p_horizontal
	_ = l_horizontal
	var l_width int64 = jm_getWidth_0(l_bufferedImage)
	_ = l_width
	if (jexc != 0) {
		return 0
	}
	var l_height int64 = jm_getHeight_0(l_bufferedImage)
	_ = l_height
	if (jexc != 0) {
		return 0
	}
	var l_cellHeight int64 = l_height
	_ = l_cellHeight
	var l_cellWidth int64 = l_height
	_ = l_cellWidth
	var l_numberOfFramesPerOrientation int64 = jidiv(l_width, l_cellWidth)
	_ = l_numberOfFramesPerOrientation
	var l_numberOfFrames int64 = l_numberOfFramesPerOrientation
	_ = l_numberOfFrames
	if jt(l_verticle) {
		l_numberOfFrames = ji((l_numberOfFrames * 2))
	}
	if jt(l_horizontal) {
		l_numberOfFrames = ji((l_numberOfFrames * 2))
	}
	jm_putF_3__hSOS(MirrorImageUtil__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_31008b2582b6, "numberOfFramesPerOrientation: "), jr_strOfLong(l_numberOfFramesPerOrientation)), jr_literal(&jls_795c35aca8dd, " numberOfFrames: ")), jr_strOfLong(l_numberOfFrames)), this, jr_literal(&jls_be21949fea30, "getImages"))
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImageArray int64 = jr_newArray(l_numberOfFrames)
	_ = l_bufferedImageArray
	if (jexc != 0) {
		return 0
	}
	var l_y int64 = 0
	_ = l_y
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70448 bool = true
		_ = jfirst_N70448
		for {
			if (!jfirst_N70448) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70448 = false
			if (!jt(jb((l_index < l_numberOfFramesPerOrientation)))) {
				break
			}
			var l_x int64 = ji((l_index * l_cellWidth))
			_ = l_x
			jr_aset(l_bufferedImageArray, l_index, jm_getSubimage_4__hIIII(l_bufferedImage, l_x, l_y, l_cellWidth, l_cellHeight))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70646 bool = true
		_ = jfirst_N70646
		for {
			if (!jfirst_N70646) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70646 = false
			if (!jt(jb((l_index < l_numberOfFramesPerOrientation)))) {
				break
			}
			jr_aset(l_bufferedImageArray, ji((l_index + l_numberOfFramesPerOrientation)), jm_getImage_3__hOZZ(this, jr_aget(l_bufferedImageArray, l_index), l_verticle, l_horizontal))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_bufferedImageArray
	return 0
	return 0
}
var jls_86170c957bd7 int64 = 0
var jls_ec437a5c98b1 int64 = 0
var jls_31008b2582b6 int64 = 0
var jls_795c35aca8dd int64 = 0
var jls_be21949fea30 int64 = 0

