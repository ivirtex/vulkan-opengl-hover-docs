[**VkGpaSessionCreateInfoAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionCreateInfoAMD.html) — Structure specifying parameters of a newly created GPA session

The `VkGpaSessionCreateInfoAMD` structure is defined as:

```c
// Provided by VK_AMD_gpa_interface
typedef struct VkGpaSessionCreateInfoAMD {
    VkStructureType sType;
    const void* pNext;
    VkGpaSessionAMD secondaryCopySource;
} VkGpaSessionCreateInfoAMD;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `secondaryCopySource` is a `VkGpaSessionAMD` handle whose results **can** be copied into this session.

## Description

When sampling counters inside secondary command buffers, repeated invocations of the same secondary command buffer cause the previous results to be overwritten. To avoid this a GPA session object’s memory layout **can** be cloned for use with multiple secondary invocations by specifying its handle in `secondaryCopySource`, allowing the new GPA session object to be the target of a copy using [vkCmdCopyGpaSessionResultsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyGpaSessionResultsAMD.html).

### Valid Usage

- `secondaryCopySource` **must** have been used previously to begin and end a session, and it **must** not have been reset since then

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateGpaSessionAMD.html)
