[**vkCopyImageToMemory**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToMemory.html) — Copy image data into host memory

To copy data from an image object to host memory, call:

```c
// Provided by VK_VERSION_1_4
VkResult vkCopyImageToMemory(
    VkDevice device,
    const VkCopyImageToMemoryInfo* pCopyImageToMemoryInfo);
```

```c
// Provided by VK_EXT_host_image_copy
// Equivalent to vkCopyImageToMemory
VkResult vkCopyImageToMemoryEXT(
    VkDevice device,
    const VkCopyImageToMemoryInfo* pCopyImageToMemoryInfo);
```

## Parameters

- `device` is the device which owns `pCopyImageToMemoryInfo->srcImage`.
- `pCopyImageToMemoryInfo` is a pointer to a [VkCopyImageToMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToMemoryInfo.html) structure describing the copy parameters.

## Description

This command is functionally similar to [vkCmdCopyImageToBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToBuffer2.html), except it is executed on the host and writes to host memory instead of a buffer. The memory of `pCopyImageToMemoryInfo->srcImage` is accessed by the host as if [coherent](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-coherent).

> If the device has written to the image memory, it is not automatically made available to the host. Before this copy command can be called, a memory barrier for this image **must** have been issued on the device with the second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) including [VK\_PIPELINE\_STAGE\_HOST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) and [VK\_ACCESS\_HOST\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_MEMORY_MAP_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkCopyImageToMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToMemoryInfo.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
