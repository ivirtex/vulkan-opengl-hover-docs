[**VkTileMemorySizeInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTileMemorySizeInfoQCOM.html) — Structure describing tile memory size in use in a render pass instance

The tile properties queried using [VK\_QCOM\_tile\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_properties.html) depend on the size of the reserved tile memory by the application. This size **can** be specified by the following structure to [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html), [VkRenderPassCreateInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo2.html) , or [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html) to specify the reserved tile memory size for the render pass object.

For dynamic render passes, this structure **can** be attached to the `pNext` member of [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html) passed to [vkGetDynamicRenderingTilePropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDynamicRenderingTilePropertiesQCOM.html).

The `VkTileMemorySizeInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_tile_memory_heap with VK_QCOM_tile_properties
typedef struct VkTileMemorySizeInfoQCOM {
    VkStructureType sType;
    const void* pNext;
    VkDeviceSize size;
} VkTileMemorySizeInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `size` is the size in bytes of tile memory used by the render pass or preserved for later use.

## Description

The returned tile properties are invalid if the `size` is not equal to the [bound tile memory’s](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-bind-tile-memory) allocation size when the render pass is executed.

If this structure is not provided, the `size` of the reserved region defaults to `0`.

> Tile memory is reserved for application use by binding tile memory objects to the command buffer.
>
> The size provided by this command is informational only for use when evaluating tile properties. If the application does not need to query the tile properties, then this size **can** be safely omitted.

### Valid Usage

- `size` must be less than or equal to the largest size memory heap with the [VK\_MEMORY\_HEAP\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) property

## See Also

[VK\_QCOM\_tile\_memory\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_memory_heap.html), [VK\_QCOM\_tile\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_properties.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
