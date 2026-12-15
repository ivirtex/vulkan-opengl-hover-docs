[**vkGetPhysicalDeviceImageFormatProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties.html) — Lists physical device's image format capabilities

To query additional capabilities specific to image types, call:

> This functionality is superseded by [vkGetPhysicalDeviceImageFormatProperties2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkGetPhysicalDeviceImageFormatProperties2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-gpdp2) for more information.

```c
// Provided by VK_VERSION_1_0
VkResult vkGetPhysicalDeviceImageFormatProperties(
    VkPhysicalDevice                            physicalDevice,
    VkFormat                                    format,
    VkImageType                                 type,
    VkImageTiling                               tiling,
    VkImageUsageFlags                           usage,
    VkImageCreateFlags                          flags,
    VkImageFormatProperties*                    pImageFormatProperties);
```

## Parameters

- `physicalDevice` is the physical device from which to query the image capabilities.
- `format` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) value specifying the image format, corresponding to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`format`.
- `type` is a [VkImageType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) value specifying the image type, corresponding to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`imageType`.
- `tiling` is a [VkImageTiling](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) value specifying the image tiling, corresponding to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`tiling`.
- `usage` is a bitmask of [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifying the intended usage of the image, corresponding to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`usage`.
- `flags` is a bitmask of [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) specifying additional parameters of the image, corresponding to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`flags`.
- `pImageFormatProperties` is a pointer to a [VkImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties.html) structure in which capabilities are returned.

## Description

The `format`, `type`, `tiling`, `usage`, and `flags` parameters correspond to parameters that would be consumed by [vkCreateImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateImage.html) (as members of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)).

If `format` is not a supported image format, or if the combination of `format`, `type`, `tiling`, `usage`, and `flags` is not supported for images, then `vkGetPhysicalDeviceImageFormatProperties` returns [VK\_ERROR\_FORMAT\_NOT\_SUPPORTED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

The limitations on an image format that are reported by `vkGetPhysicalDeviceImageFormatProperties` have the following property: if `usage1` and `usage2` of type [VkImageUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags.html) are such that the bits set in `usage1` are a subset of the bits set in `usage2`, and `flags1` and `flags2` of type [VkImageCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags.html) are such that the bits set in `flags1` are a subset of the bits set in `flags2`, then the limitations for `usage1` and `flags1` **must** be no more strict than the limitations for `usage2` and `flags2`, for all values of `format`, `type`, and `tiling`.

If the [`hostImageCopy`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-hostImageCopy) feature is supported, and:

- `usage` includes [VK\_IMAGE\_USAGE\_SAMPLED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html), and
- `flags` does not include any of [VK\_IMAGE\_CREATE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), [VK\_IMAGE\_CREATE\_SPARSE\_RESIDENCY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), or [VK\_IMAGE\_CREATE\_SPARSE\_ALIASED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)

Then the result of calls to `vkGetPhysicalDeviceImageFormatProperties` with identical parameters except for the inclusion of [VK\_IMAGE\_USAGE\_HOST\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) in `usage` **must** be identical.

### Valid Usage

- `tiling` **must** not be [VK\_IMAGE\_TILING\_DRM\_FORMAT\_MODIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_FORMAT_NOT_SUPPORTED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkImageCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags.html), [VkImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties.html), [VkImageTiling](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), [VkImageType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html), [VkImageUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
