[**vkRegisterCustomBorderColorEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkRegisterCustomBorderColorEXT.html) — Register a custom border color

To register a custom border color, call:

```c
// Provided by VK_EXT_custom_border_color with VK_EXT_descriptor_heap
VkResult vkRegisterCustomBorderColorEXT(
    VkDevice device,
    const VkSamplerCustomBorderColorCreateInfoEXT* pBorderColor,
    VkBool32 requestIndex,
    uint32_t* pIndex);
```

## Parameters

- `device` is the logical device where the border color is registered.
- `pBorderColor` is a pointer to a [VkSamplerCustomBorderColorCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCustomBorderColorCreateInfoEXT.html) structure specifying the custom border color value to register.
- `requestIndex` is a Boolean value indicating if a specific index is requested or not.
- `pIndex` is a pointer to a `uint32_t` index value that will be written by the command upon success.

## Description

If `requestIndex` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the value present in `pIndex` when passed to the command is a requested index, and rather than returning a new index, the implementation will attempt to register that index, leaving the value intact. If the implementation is unable to register a requested index, [VK\_ERROR\_INVALID\_OPAQUE\_CAPTURE\_ADDRESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned. If an index has not been registered (either explicitly or implicitly by creating a sampler object), or if it has been subsequently unregistered, the implementation **must** register that index successfully.

If `requestIndex` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), the value stored in `pIndex` is ignored, and a new index will be returned if the implementation is able to register a new index. If the implementation is unable to register a new index, [VK\_ERROR\_TOO\_MANY\_OBJECTS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned.

If an index is successfully registered, it **can** be used when writing a sampler descriptor or creating a sampler object to use with the custom border color, via [VkSamplerCustomBorderColorIndexCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCustomBorderColorIndexCreateInfoEXT.html).

> The type of border color is not specified by this command ([VK\_BORDER\_COLOR\_FLOAT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) vs. [VK\_BORDER\_COLOR\_INT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html)); the data will be interpreted at the point the border color is sampled with an actual sampler. Implementations are expected to store the data as raw bytes if they do not need the format to be specified.

### Valid Usage

- If `requestIndex` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the value stored in `pIndex` **must** be less than [maxCustomBorderColorSamplers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxCustomBorderColorSamplers)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_OPAQUE_CAPTURE_ADDRESS`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_custom\_border\_color](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_custom_border_color.html), [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSamplerCustomBorderColorCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCustomBorderColorCreateInfoEXT.html)
