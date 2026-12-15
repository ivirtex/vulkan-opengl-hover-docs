[**VkImageViewCreateFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html) — Bitmask specifying additional parameters of an image view

Bits which **can** be set in [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html)::`flags`, specifying additional parameters of an image view, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkImageViewCreateFlagBits {
  // Provided by VK_EXT_fragment_density_map
    VK_IMAGE_VIEW_CREATE_FRAGMENT_DENSITY_MAP_DYNAMIC_BIT_EXT = 0x00000001,
  // Provided by VK_EXT_descriptor_buffer
    VK_IMAGE_VIEW_CREATE_DESCRIPTOR_BUFFER_CAPTURE_REPLAY_BIT_EXT = 0x00000004,
  // Provided by VK_EXT_fragment_density_map2
    VK_IMAGE_VIEW_CREATE_FRAGMENT_DENSITY_MAP_DEFERRED_BIT_EXT = 0x00000002,
} VkImageViewCreateFlagBits;
```

## Description

- [VK\_IMAGE\_VIEW\_CREATE\_FRAGMENT\_DENSITY\_MAP\_DYNAMIC\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html) specifies that the fragment density map will be read by the device during [VK\_PIPELINE\_STAGE\_FRAGMENT\_DENSITY\_PROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html).
- [VK\_IMAGE\_VIEW\_CREATE\_FRAGMENT\_DENSITY\_MAP\_DEFERRED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html) specifies that the fragment density map will be read by the host during [vkEndCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkEndCommandBuffer.html) for the primary command buffer that the render pass is recorded into.
- [VK\_IMAGE\_VIEW\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html) specifies that the image view **can** be used with descriptor buffers when capturing and replaying (e.g. for trace capture and replay), see [VkOpaqueCaptureDescriptorDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpaqueCaptureDescriptorDataCreateInfoEXT.html) for more detail.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkImageViewCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlags.html)
