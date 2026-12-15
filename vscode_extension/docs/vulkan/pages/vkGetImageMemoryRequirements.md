[**vkGetImageMemoryRequirements**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageMemoryRequirements.html) — Returns the memory requirements for specified Vulkan object

To determine the memory requirements for an image resource which is not created with the [VK\_IMAGE\_CREATE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) flag set, call:

```c
// Provided by VK_VERSION_1_0
void vkGetImageMemoryRequirements(
    VkDevice device,
    VkImage image,
    VkMemoryRequirements* pMemoryRequirements);
```

## Parameters

- `device` is the logical device that owns the image.
- `image` is the image to query.
- `pMemoryRequirements` is a pointer to a [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure in which the memory requirements of the image object are returned.

### Valid Usage

- `image` **must** not have been created with the [VK\_IMAGE\_CREATE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) flag set
- If `image` was created with the [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html) external memory handle type, then `image` **must** be bound to memory
- If `image` was created with the [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_SCREEN\_BUFFER\_BIT\_QNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html) external memory handle type, then `image` **must** be bound to memory

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html)
