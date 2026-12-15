[**VkRenderingFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBits.html) — Bitmask specifying additional properties of a dynamic render pass instance

Bits which **can** be set in [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)::`flags` describing additional properties of the render pass are:

```c
// Provided by VK_VERSION_1_3
typedef enum VkRenderingFlagBits {
    VK_RENDERING_CONTENTS_SECONDARY_COMMAND_BUFFERS_BIT = 0x00000001,
    VK_RENDERING_SUSPENDING_BIT = 0x00000002,
    VK_RENDERING_RESUMING_BIT = 0x00000004,
  // Provided by VK_EXT_legacy_dithering with (VK_KHR_dynamic_rendering or VK_VERSION_1_3) and (VK_VERSION_1_4 or VK_KHR_extended_flags or VK_KHR_maintenance5)
    VK_RENDERING_ENABLE_LEGACY_DITHERING_BIT_EXT = 0x00000008,
  // Provided by VK_KHR_maintenance7
    VK_RENDERING_CONTENTS_INLINE_BIT_KHR = 0x00000010,
  // Provided by VK_VALVE_fragment_density_map_layered
    VK_RENDERING_PER_LAYER_FRAGMENT_DENSITY_BIT_VALVE = 0x00000020,
  // Provided by VK_EXT_custom_resolve with VK_KHR_dynamic_rendering or VK_VERSION_1_3
    VK_RENDERING_FRAGMENT_REGION_BIT_EXT = 0x00000040,
  // Provided by VK_EXT_custom_resolve with VK_KHR_dynamic_rendering or VK_VERSION_1_3
    VK_RENDERING_CUSTOM_RESOLVE_BIT_EXT = 0x00000080,
  // Provided by VK_KHR_maintenance10 with (VK_VERSION_1_4 or VK_KHR_dynamic_rendering_local_read) and (VK_VERSION_1_3 or VK_KHR_dynamic_rendering)
    VK_RENDERING_LOCAL_READ_CONCURRENT_ACCESS_CONTROL_BIT_KHR = 0x00000100,
  // Provided by VK_KHR_dynamic_rendering
    VK_RENDERING_CONTENTS_SECONDARY_COMMAND_BUFFERS_BIT_KHR = VK_RENDERING_CONTENTS_SECONDARY_COMMAND_BUFFERS_BIT,
  // Provided by VK_KHR_dynamic_rendering
    VK_RENDERING_SUSPENDING_BIT_KHR = VK_RENDERING_SUSPENDING_BIT,
  // Provided by VK_KHR_dynamic_rendering
    VK_RENDERING_RESUMING_BIT_KHR = VK_RENDERING_RESUMING_BIT,
  // Provided by VK_EXT_nested_command_buffer
    VK_RENDERING_CONTENTS_INLINE_BIT_EXT = VK_RENDERING_CONTENTS_INLINE_BIT_KHR,
} VkRenderingFlagBits;
```

```c
// Provided by VK_KHR_dynamic_rendering
// Equivalent to VkRenderingFlagBits
typedef VkRenderingFlagBits VkRenderingFlagBitsKHR;
```

## Description

- [VK\_RENDERING\_CONTENTS\_SECONDARY\_COMMAND\_BUFFERS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) specifies that contents for the render pass instance will be recorded in secondary command buffers, and [vkCmdExecuteCommands](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteCommands.html) is the only valid command in the command buffer until [vkCmdEndRendering2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRendering2KHR.html) or [vkCmdEndRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRendering.html). If the [`nestedCommandBuffer`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nestedCommandBuffer) feature is enabled, the contents **can** come from both inline and [vkCmdExecuteCommands](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteCommands.html).
- [VK\_RENDERING\_RESUMING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) specifies that the render pass instance is resuming an earlier suspended render pass instance.
- [VK\_RENDERING\_SUSPENDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) specifies that the render pass instance will be suspended.
- [VK\_RENDERING\_ENABLE\_LEGACY\_DITHERING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) specifies that [Legacy Dithering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-legacy-dithering) is enabled for the render pass instance.
- [VK\_RENDERING\_CONTENTS\_INLINE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) specifies that contents for the render pass instance **can** be recorded inline within the current command buffer. This **can** be combined with the [VK\_RENDERING\_CONTENTS\_SECONDARY\_COMMAND\_BUFFERS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) bit to allow contents to be recorded both inline and in secondary command buffers.
- [VK\_RENDERING\_PER\_LAYER\_FRAGMENT\_DENSITY\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) specifies that the render pass **can** be used with layered fragment density maps.
- [VK\_RENDERING\_LOCAL\_READ\_CONCURRENT\_ACCESS\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) specifies that [VK\_RENDERING\_ATTACHMENT\_INPUT\_ATTACHMENT\_FEEDBACK\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html) will always be specified for any attachment which invokes the behavior described by [that flag](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#rendering-attachment-input-attachment-feedback).
- [VK\_RENDERING\_FRAGMENT\_REGION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) specifies that the render pass **can** access samples which are not covered in its `SampleMask`.
- [VK\_RENDERING\_CUSTOM\_RESOLVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) specifies that the render pass contains a custom resolve. When this bit is set, [vkCmdBeginCustomResolveEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginCustomResolveEXT.html) **can** be called.

The contents of `pRenderingInfo` **must** match between suspended render pass instances and the render pass instances that resume them, other than the presence or absence of the [VK\_RENDERING\_RESUMING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html), [VK\_RENDERING\_SUSPENDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html), and [VK\_RENDERING\_CONTENTS\_SECONDARY\_COMMAND\_BUFFERS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) flags. No action or synchronization commands, or other render pass instances, are allowed between suspending and resuming render pass instances.

## See Also

[VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkRenderingFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlags.html)
