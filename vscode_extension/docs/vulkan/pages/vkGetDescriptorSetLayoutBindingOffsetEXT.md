[**vkGetDescriptorSetLayoutBindingOffsetEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDescriptorSetLayoutBindingOffsetEXT.html) — Get the offset of a binding within a descriptor set layout

To get the offset of a binding within a descriptor set layout in memory, call:

> This functionality is superseded by [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-descriptor-sets) for more information.

```c
// Provided by VK_EXT_descriptor_buffer
void vkGetDescriptorSetLayoutBindingOffsetEXT(
    VkDevice                                    device,
    VkDescriptorSetLayout                       layout,
    uint32_t                                    binding,
    VkDeviceSize*                               pOffset);
```

## Parameters

- `device` is the logical device that gets the offset.
- `layout` is the descriptor set layout being queried.
- `binding` is the binding number being queried.
- `pOffset` is a pointer to [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) where the byte offset of the binding will be written.

## Description

Each binding in a descriptor set layout is assigned an offset in memory by the implementation. When a shader accesses a resource with that binding, it will access the bound descriptor buffer from that offset to look for its descriptor. This command provides an application with that offset, so that descriptors can be placed in the correct locations. The precise location accessed by a shader for a given descriptor is as follows:

location = bufferAddress + setOffset + descriptorOffset + (arrayElement × descriptorSize)

where bufferAddress and setOffset are the base address and offset for the identified descriptor set as specified by [vkCmdBindDescriptorBuffersEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindDescriptorBuffersEXT.html) and [vkCmdSetDescriptorBufferOffsetsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDescriptorBufferOffsetsEXT.html), descriptorOffset is the offset for the binding returned by this command, arrayElement is the index into the array specified in the shader, and descriptorSize is the size of the relevant descriptor as obtained from [VkPhysicalDeviceDescriptorBufferPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorBufferPropertiesEXT.html). Applications are responsible for placing valid descriptors at the expected location in order for a shader to access it. The overall offset added to bufferAddress to calculate location **must** be less than [VkPhysicalDeviceDescriptorBufferPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorBufferPropertiesEXT.html)::`maxSamplerDescriptorBufferRange` for samplers and [VkPhysicalDeviceDescriptorBufferPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorBufferPropertiesEXT.html)::`maxResourceDescriptorBufferRange` for resources.

If any `binding` in `layout` is [VK\_DESCRIPTOR\_BINDING\_VARIABLE\_DESCRIPTOR\_COUNT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlagBitsEXT.html), that `binding` **must** have the largest offset of any `binding`.

A descriptor `binding` with type [VK\_DESCRIPTOR\_TYPE\_MUTABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) **can** be used. Any potential types in [VkMutableDescriptorTypeCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMutableDescriptorTypeCreateInfoEXT.html)::`pDescriptorTypes` for `binding` share the same offset. If the size of the [mutable descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-mutable) is larger than the size of a concrete descriptor type being accessed, the padding area is ignored by the implementation.

### Valid Usage

- The [`descriptorBuffer`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorBuffer) feature **must** be enabled
- `layout` **must** have been created with the [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) flag set
- `layout` **must** have not been created with the [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_PUSH\_DESCRIPTOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) flag set
- `layout` **must** have not been created with the [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_EMBEDDED\_IMMUTABLE\_SAMPLERS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) flag set

## See Also

[VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html), [VkDescriptorSetLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayout.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
