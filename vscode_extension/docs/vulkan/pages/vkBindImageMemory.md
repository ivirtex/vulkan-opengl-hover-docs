[**vkBindImageMemory**](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindImageMemory.html) — Bind device memory to an image object

To attach memory to a `VkImage` object created without the [VK\_IMAGE\_CREATE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) set, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkBindImageMemory(
    VkDevice device,
    VkImage image,
    VkDeviceMemory memory,
    VkDeviceSize memoryOffset);
```

## Parameters

- `device` is the logical device that owns the image and memory.
- `image` is the image.
- `memory` is the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object describing the device memory to attach.
- `memoryOffset` is the start offset of the region of `memory` which is to be bound to the image. The number of bytes returned in the `VkMemoryRequirements`::`size` member in `memory`, starting from `memoryOffset` bytes, will be bound to the specified image.

## Description

`vkBindImageMemory` is equivalent to passing the same parameters through [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html) to [vkBindImageMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindImageMemory2.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindImageMemory.html#_description)

### Host Synchronization

- Host access to `image` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html)
