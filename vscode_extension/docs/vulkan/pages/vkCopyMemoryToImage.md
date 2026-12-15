[**vkCopyMemoryToImage**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToImage.html) — Copy data from host memory into an image

To copy data from host memory to an image object, call:

```c
// Provided by VK_VERSION_1_4
VkResult vkCopyMemoryToImage(
    VkDevice device,
    const VkCopyMemoryToImageInfo* pCopyMemoryToImageInfo);
```

```c
// Provided by VK_EXT_host_image_copy
// Equivalent to vkCopyMemoryToImage
VkResult vkCopyMemoryToImageEXT(
    VkDevice device,
    const VkCopyMemoryToImageInfo* pCopyMemoryToImageInfo);
```

## Parameters

- `device` is the device which owns `pCopyMemoryToImageInfo->dstImage`.
- `pCopyMemoryToImageInfo` is a pointer to a [VkCopyMemoryToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageInfo.html) structure describing the copy parameters.

## Description

This command is functionally similar to [vkCmdCopyBufferToImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBufferToImage2.html), except it is executed on the host and reads from host memory instead of a buffer. The memory of `pCopyMemoryToImageInfo->dstImage` is accessed by the host as if [coherent](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-coherent).

> Because queue submissions [automatically make host memory visible to the device](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-host-writes), there would not be a need for a memory barrier before using the results of this copy operation on the device.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_MEMORY_MAP_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkCopyMemoryToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageInfo.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
