[**vkSetHdrMetadataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetHdrMetadataEXT.html) — Set HDR metadata

To provide HDR metadata to an implementation, call:

```c
// Provided by VK_EXT_hdr_metadata
void vkSetHdrMetadataEXT(
    VkDevice device,
    uint32_t swapchainCount,
    const VkSwapchainKHR* pSwapchains,
    const VkHdrMetadataEXT* pMetadata);
```

## Parameters

- `device` is the logical device where the swapchain(s) were created.
- `swapchainCount` is the number of swapchains included in `pSwapchains`.
- `pSwapchains` is a pointer to an array of `swapchainCount` [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html) handles.
- `pMetadata` is a pointer to an array of `swapchainCount` [VkHdrMetadataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrMetadataEXT.html) structures.

## Description

The metadata will be applied to the specified [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html) objects at the next [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) call using that [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html) object. The metadata will persist until a subsequent `vkSetHdrMetadataEXT` changes it.

### Host Synchronization

- Host access to each member of `pSwapchains` **must** be externally synchronized

## See Also

[VK\_EXT\_hdr\_metadata](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_hdr_metadata.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkHdrMetadataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrMetadataEXT.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
