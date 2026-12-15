[**VkDescriptorBufferBindingInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBufferBindingInfoEXT.html) — Structure specifying descriptor buffer binding information

Data describing a descriptor buffer binding is passed in a `VkDescriptorBufferBindingInfoEXT` structure:

> This functionality is superseded by [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-descriptor-sets) for more information.

```c
// Provided by VK_EXT_descriptor_buffer
typedef struct VkDescriptorBufferBindingInfoEXT {
    VkStructureType       sType;
    const void*           pNext;
    VkDeviceAddress       address;
    VkBufferUsageFlags    usage;
} VkDescriptorBufferBindingInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `address` is a [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) specifying the device address defining the descriptor buffer to be bound.
- `usage` is a bitmask of [VkBufferUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) specifying the [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html)::`usage` for the buffer from which `address` was queried. Usage flags other than [VK\_BUFFER\_USAGE\_RESOURCE\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html), [VK\_BUFFER\_USAGE\_SAMPLER\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html), and [VK\_BUFFER\_USAGE\_PUSH\_DESCRIPTORS\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) are ignored.

## Description

If the `pNext` chain includes a [VkBufferUsageFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html) structure, [VkBufferUsageFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html)::`usage` from that structure is used instead of `usage` from this structure.

### Valid Usage

- If the `pNext` chain does not include a [VkBufferUsageFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html) structure, `usage` **must** be a valid combination of [VkBufferUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) values
- If the `pNext` chain does not include a [VkBufferUsageFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html) structure, `usage` **must** not be 0
- The `usage` must include at least one of [VK\_BUFFER\_USAGE\_RESOURCE\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html), [VK\_BUFFER\_USAGE\_SAMPLER\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html), or [VK\_BUFFER\_USAGE\_PUSH\_DESCRIPTORS\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)
- If [`VkPhysicalDeviceDescriptorBufferPropertiesEXT`::`bufferlessPushDescriptors`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-bufferlessPushDescriptors) is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), and `usage` contains [VK\_BUFFER\_USAGE\_PUSH\_DESCRIPTORS\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html), then the `pNext` chain **must** include a [VkDescriptorBufferBindingPushDescriptorBufferHandleEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBufferBindingPushDescriptorBufferHandleEXT.html) structure
- `address` **must** be aligned to [VkPhysicalDeviceDescriptorBufferPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorBufferPropertiesEXT.html)::`descriptorBufferOffsetAlignment`
- If `usage` includes [VK\_BUFFER\_USAGE\_SAMPLER\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html), `address` **must** be a device address allocated to the application from a buffer created with the [VK\_BUFFER\_USAGE\_SAMPLER\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set
- If `usage` includes [VK\_BUFFER\_USAGE\_RESOURCE\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html), `address` **must** be a device address allocated to the application from a buffer created with the [VK\_BUFFER\_USAGE\_RESOURCE\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set
- If `usage` includes [VK\_BUFFER\_USAGE\_PUSH\_DESCRIPTORS\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html), `address` **must** be a device address allocated to the application from a buffer created with the [VK\_BUFFER\_USAGE\_PUSH\_DESCRIPTORS\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set

## See Also

[VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html), [VkBufferUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBindDescriptorBuffersEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindDescriptorBuffersEXT.html)
