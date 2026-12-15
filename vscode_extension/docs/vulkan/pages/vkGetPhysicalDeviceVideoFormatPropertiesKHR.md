[**vkGetPhysicalDeviceVideoFormatPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoFormatPropertiesKHR.html) — Query supported video decode and encode image formats and capabilities

To enumerate the supported video formats and corresponding capabilities for a specific video profile, call:

```c
// Provided by VK_KHR_video_queue
VkResult vkGetPhysicalDeviceVideoFormatPropertiesKHR(
    VkPhysicalDevice physicalDevice,
    const VkPhysicalDeviceVideoFormatInfoKHR* pVideoFormatInfo,
    uint32_t* pVideoFormatPropertyCount,
    VkVideoFormatPropertiesKHR* pVideoFormatProperties);
```

## Parameters

- `physicalDevice` is the physical device from which to query the video format properties.
- `pVideoFormatInfo` is a pointer to a [VkPhysicalDeviceVideoFormatInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoFormatInfoKHR.html) structure specifying the usage and video profiles for which supported image formats and capabilities are returned.
- `pVideoFormatPropertyCount` is a pointer to an integer related to the number of video format properties available or queried, as described below.
- `pVideoFormatProperties` is a pointer to an array of [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html) structures in which supported image formats and capabilities are returned.

## Description

If `pVideoFormatProperties` is `NULL`, then the number of video format properties supported for the given `physicalDevice` is returned in `pVideoFormatPropertyCount`. Otherwise, `pVideoFormatPropertyCount` **must** point to a variable set by the application to the number of elements in the `pVideoFormatProperties` array, and on return the variable is overwritten with the number of values actually written to `pVideoFormatProperties`. If the value of `pVideoFormatPropertyCount` is less than the number of video format properties supported, at most `pVideoFormatPropertyCount` values will be written to `pVideoFormatProperties`, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available values were returned.

Video format properties are always queried with respect to a specific set of video profiles. These are specified by chaining the [VkVideoProfileListInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileListInfoKHR.html) structure to `pVideoFormatInfo`.

For most use cases, the images are used by a single video session and a single video profile is provided. For a use case such as video transcoding, where a decode session output image **can** be used as encode input in one or more encode sessions, multiple video profiles corresponding to the video sessions that will share the image **must** be provided.

If any of the [video profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profiles) specified via [VkVideoProfileListInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileListInfoKHR.html)::`pProfiles` are not supported, then this command returns one of the [video-profile-specific error codes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profile-error-codes). Furthermore, if [VkPhysicalDeviceVideoFormatInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoFormatInfoKHR.html)::`imageUsage` includes any image usage flags not supported by the specified video profiles, then this command returns [VK\_ERROR\_IMAGE\_USAGE\_NOT\_SUPPORTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

If the decode capability flags include [VK\_VIDEO\_DECODE\_CAPABILITY\_DPB\_AND\_OUTPUT\_COINCIDE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeCapabilityFlagBitsKHR.html), then querying video format properties that support both decode DPB and output usage **can** be done by including both [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) and [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) in [VkPhysicalDeviceVideoFormatInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoFormatInfoKHR.html)::`imageUsage`. However, even in this case, querying video format properties with [VkPhysicalDeviceVideoFormatInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoFormatInfoKHR.html)::`imageUsage` including only [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) or [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) will also return formats supporting both.

> This enables applications to be able to query all formats supporting [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) and/or [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) by just including one of the flags, respectively, regardless of whether the implementation supports [VK\_VIDEO\_DECODE\_CAPABILITY\_DPB\_AND\_OUTPUT\_COINCIDE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeCapabilityFlagBitsKHR.html), [VK\_VIDEO\_DECODE\_CAPABILITY\_DPB\_AND\_OUTPUT\_DISTINCT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeCapabilityFlagBitsKHR.html), or both. This makes enumerating decode DPB and output formats simpler and unified.

The `imageUsage` member of the [VkPhysicalDeviceVideoFormatInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoFormatInfoKHR.html) structure specifies the expected video usage flags that the returned video formats **must** support. Correspondingly, the `imageUsageFlags` member of each [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html) structure returned will contain at least the same set of image usage flags.

If the `pNext` chain includes a [VkImageUsageFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2CreateInfoKHR.html) structure, `usage` from that structure specifies the expected video usage flags instead of [VkPhysicalDeviceVideoFormatInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoFormatInfoKHR.html)::`imageUsage`.

If the implementation supports using images of a particular format in operations other than video decode/encode then the `imageUsageFlags` member of the corresponding [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html) structure returned will include additional image usage flags indicating that.

> For most use cases, only decode or encode related usage flags are going to be specified. For a use case such as transcode, if the image were to be shared between decode and encode session(s), then both decode and encode related usage flags **can** be set.

Multiple `VkVideoFormatPropertiesKHR` entries **may** be returned with the same `format` member with different `componentMapping`, `imageType`, or `imageTiling` values, as described later.

If [VkPhysicalDeviceVideoFormatInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoFormatInfoKHR.html)::`imageUsage` includes [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_QUANTIZATION\_DELTA\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) or [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_EMPHASIS\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html), multiple `VkVideoFormatPropertiesKHR` entries **may** be returned with the same `format`, `componentMapping`, `imageType`, and `imageTiling` member values, but different `quantizationMapTexelSize` returned in the [VkVideoFormatQuantizationMapPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatQuantizationMapPropertiesKHR.html) structure, if one is included in the [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html)::`pNext` chain, when the queried [quantization map type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quantization-map) supports multiple distinct [quantization map texel sizes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quantization-map-texel-size).

In addition, a different set of `VkVideoFormatPropertiesKHR` entries **may** be returned depending on the `imageUsage` member of the `VkPhysicalDeviceVideoFormatInfoKHR` structure, even for the same set of video profiles, for example, based on whether encode input, encode DPB, decode output, and/or decode DPB usage is requested.

The application **can** select the parameters returned in the `VkVideoFormatPropertiesKHR` entries and use compatible parameters when creating the input, output, and DPB images. The implementation will report all image creation and usage flags that are valid for images used with the requested video profiles but applications **should** create images only with those that are necessary for the particular use case.

Before creating an image, the application **can** obtain the complete set of supported image format features by calling [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) using parameters derived from the members of one of the reported `VkVideoFormatPropertiesKHR` entries and adding the same [VkVideoProfileListInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileListInfoKHR.html) structure to the `pNext` chain of [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html).

The following applies to all `VkVideoFormatPropertiesKHR` entries returned by `vkGetPhysicalDeviceVideoFormatPropertiesKHR`:

- [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html) **must** succeed when called with `VkVideoFormatPropertiesKHR`::`format`
- If `VkVideoFormatPropertiesKHR`::`imageTiling` is [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), then the `optimalTilingFeatures` returned by [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html) **must** include all format features required by the image usage flags reported in `VkVideoFormatPropertiesKHR`::`imageUsageFlags` for the format, as indicated in the [Format Feature Dependent Usage Flags](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#format-feature-dependent-usage-flags) section.
- If `VkVideoFormatPropertiesKHR`::`imageTiling` is [VK\_IMAGE\_TILING\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), then the `linearTilingFeatures` returned by [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html) **must** include all format features required by the image usage flags reported in `VkVideoFormatPropertiesKHR`::`imageUsageFlags` for the format, as indicated in the [Format Feature Dependent Usage Flags](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#format-feature-dependent-usage-flags) section.
- [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) **must** succeed when called with a [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html) structure containing the following information:

  - The `pNext` chain including the same [VkVideoProfileListInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileListInfoKHR.html) structure used to call `vkGetPhysicalDeviceVideoFormatPropertiesKHR`.
  - `format` set to the value of `VkVideoFormatPropertiesKHR`::`format`.
  - `type` set to the value of `VkVideoFormatPropertiesKHR`::`imageType`.
  - `tiling` set to the value of `VkVideoFormatPropertiesKHR`::`imageTiling`.
  - `usage` set to the value of `VkVideoFormatPropertiesKHR`::`imageUsageFlags`.
  - `flags` set to the value of `VkVideoFormatPropertiesKHR`::`imageCreateFlags`.

The `componentMapping` member of `VkVideoFormatPropertiesKHR` defines the ordering of the Y′CBCR color channels from the perspective of the video codec operations specified in [VkVideoProfileListInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileListInfoKHR.html). For example, if the implementation produces video decode output with the format [VK\_FORMAT\_G8\_B8R8\_2PLANE\_420\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) where the blue and red chrominance channels are swapped then the `componentMapping` member of the corresponding `VkVideoFormatPropertiesKHR` structure will have the following member values:

```c++
components.r = VK_COMPONENT_SWIZZLE_B;        // Cb component
components.g = VK_COMPONENT_SWIZZLE_IDENTITY; // Y component
components.b = VK_COMPONENT_SWIZZLE_R;        // Cr component
components.a = VK_COMPONENT_SWIZZLE_IDENTITY; // unused, defaults to 1.0
```

### Valid Usage

- The `pNext` chain of `pVideoFormatInfo` **must** include a [VkVideoProfileListInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileListInfoKHR.html) structure with `profileCount` greater than `0`
- If the `pNext` chain of `pVideoFormatInfo` includes a [VkVideoEncodeProfileRgbConversionInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeProfileRgbConversionInfoVALVE.html) structure, then the [`videoEncodeRgbConversion`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-videoEncodeRgbConversion) feature **must** be supported

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_IMAGE_USAGE_NOT_SUPPORTED_KHR`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`, `VK_ERROR_VIDEO_PICTURE_LAYOUT_NOT_SUPPORTED_KHR`, `VK_ERROR_VIDEO_PROFILE_CODEC_NOT_SUPPORTED_KHR`, `VK_ERROR_VIDEO_PROFILE_FORMAT_NOT_SUPPORTED_KHR`, `VK_ERROR_VIDEO_PROFILE_OPERATION_NOT_SUPPORTED_KHR`

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkPhysicalDeviceVideoFormatInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoFormatInfoKHR.html), [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html)
