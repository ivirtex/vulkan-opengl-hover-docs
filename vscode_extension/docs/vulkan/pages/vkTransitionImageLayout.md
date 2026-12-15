[**vkTransitionImageLayout**](https://docs.vulkan.org/refpages/latest/refpages/source/vkTransitionImageLayout.html) — Perform an image layout transition on the host

To perform an image layout transition on the host, call:

```c
// Provided by VK_VERSION_1_4
VkResult vkTransitionImageLayout(
    VkDevice device,
    uint32_t transitionCount,
    const VkHostImageLayoutTransitionInfo* pTransitions);
```

```c
// Provided by VK_EXT_host_image_copy
// Equivalent to vkTransitionImageLayout
VkResult vkTransitionImageLayoutEXT(
    VkDevice device,
    uint32_t transitionCount,
    const VkHostImageLayoutTransitionInfo* pTransitions);
```

## Parameters

- `device` is the device which owns `pTransitions`\[i].`image`.
- `transitionCount` is the number of image layout transitions to perform.
- `pTransitions` is a pointer to an array of [VkHostImageLayoutTransitionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageLayoutTransitionInfo.html) structures specifying the image and [subresource ranges](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-views) within them to transition.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_MEMORY_MAP_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkHostImageLayoutTransitionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageLayoutTransitionInfo.html)
