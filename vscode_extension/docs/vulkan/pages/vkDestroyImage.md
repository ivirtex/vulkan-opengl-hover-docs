[**vkDestroyImage**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyImage.html) — Destroy an image object

To destroy an image, call:

```c
// Provided by VK_VERSION_1_0
void vkDestroyImage(
    VkDevice device,
    VkImage image,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the image.
- `image` is the image to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `image`, either directly or via a `VkImageView`, **must** have completed execution
- If `VkAllocationCallbacks` were provided when `image` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `image` was created, `pAllocator` **must** be `NULL`
- `image` **must** not have been acquired from [vkGetSwapchainImagesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainImagesKHR.html)

### Host Synchronization

- Host access to `image` **must** be externally synchronized

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html)
