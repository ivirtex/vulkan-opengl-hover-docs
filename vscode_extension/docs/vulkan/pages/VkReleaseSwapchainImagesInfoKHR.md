[**VkReleaseSwapchainImagesInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkReleaseSwapchainImagesInfoKHR.html) — Structure describing a list of swapchain image indices to be released

The `VkReleaseSwapchainImagesInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_swapchain_maintenance1
typedef struct VkReleaseSwapchainImagesInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkSwapchainKHR swapchain;
    uint32_t imageIndexCount;
    const uint32_t* pImageIndices;
} VkReleaseSwapchainImagesInfoKHR;
```

```c
// Provided by VK_EXT_swapchain_maintenance1
// Equivalent to VkReleaseSwapchainImagesInfoKHR
typedef VkReleaseSwapchainImagesInfoKHR VkReleaseSwapchainImagesInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `swapchain` is a swapchain to which images are being released.
- `imageIndexCount` is the number of image indices to be released.
- `pImageIndices` is a pointer to an array of indices into the array of `swapchain`’s presentable images, with `imageIndexCount` entries.

### Valid Usage

- Each element of `pImageIndices` **must** be the index of a presentable image acquired from the swapchain specified by `swapchain`
- All uses of presentable images identified by elements of `pImageIndices` **must** have completed execution

### Host Synchronization

- Host access to `swapchain` **must** be externally synchronized

## See Also

[VK\_EXT\_swapchain\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_swapchain_maintenance1.html), [VK\_KHR\_swapchain\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain_maintenance1.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html), [vkReleaseSwapchainImagesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseSwapchainImagesKHR.html), [vkReleaseSwapchainImagesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseSwapchainImagesKHR.html)
