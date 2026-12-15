[**VkMutableDescriptorTypeListEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMutableDescriptorTypeListEXT.html) — Structure describing descriptor types that a given descriptor may mutate to

The list of potential descriptor types a given mutable descriptor **can** mutate to is passed in a `VkMutableDescriptorTypeListEXT` structure.

The `VkMutableDescriptorTypeListEXT` structure is defined as:

> This functionality is superseded by [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-descriptor-sets) for more information.

```c
// Provided by VK_EXT_mutable_descriptor_type
typedef struct VkMutableDescriptorTypeListEXT {
    uint32_t                   descriptorTypeCount;
    const VkDescriptorType*    pDescriptorTypes;
} VkMutableDescriptorTypeListEXT;
```

```c
// Provided by VK_VALVE_mutable_descriptor_type
// Equivalent to VkMutableDescriptorTypeListEXT
typedef VkMutableDescriptorTypeListEXT VkMutableDescriptorTypeListVALVE;
```

## Members

- `descriptorTypeCount` is the number of elements in `pDescriptorTypes`.
- `pDescriptorTypes` is `NULL` or a pointer to an array of `descriptorTypeCount` [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) values defining which descriptor types a given binding may mutate to.

### Valid Usage

- `descriptorTypeCount` **must** not be `0` if the corresponding binding is of [VK\_DESCRIPTOR\_TYPE\_MUTABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- `pDescriptorTypes` **must** be a valid pointer to an array of `descriptorTypeCount` valid, unique [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) values if the given binding is of [VK\_DESCRIPTOR\_TYPE\_MUTABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) type
- `descriptorTypeCount` **must** be `0` if the corresponding binding is not of [VK\_DESCRIPTOR\_TYPE\_MUTABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- `pDescriptorTypes` **must** not contain [VK\_DESCRIPTOR\_TYPE\_MUTABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- `pDescriptorTypes` **must** not contain [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- `pDescriptorTypes` **must** not contain [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- `pDescriptorTypes` **must** not contain [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- `pDescriptorTypes` **must** not contain [VK\_DESCRIPTOR\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)

## See Also

[VK\_EXT\_mutable\_descriptor\_type](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_mutable_descriptor_type.html), [VK\_VALVE\_mutable\_descriptor\_type](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_mutable_descriptor_type.html), [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VkMutableDescriptorTypeCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMutableDescriptorTypeCreateInfoEXT.html)
