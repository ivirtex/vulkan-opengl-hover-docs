[**VkPipelineTessellationDomainOriginStateCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineTessellationDomainOriginStateCreateInfo.html) — Structure specifying the orientation of the tessellation domain

The `VkPipelineTessellationDomainOriginStateCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkPipelineTessellationDomainOriginStateCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkTessellationDomainOrigin domainOrigin;
} VkPipelineTessellationDomainOriginStateCreateInfo;
```

```c
// Provided by VK_KHR_maintenance2
// Equivalent to VkPipelineTessellationDomainOriginStateCreateInfo
typedef VkPipelineTessellationDomainOriginStateCreateInfo VkPipelineTessellationDomainOriginStateCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `domainOrigin` is a [VkTessellationDomainOrigin](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOrigin.html) value controlling the origin of the tessellation domain space.

## Description

If the `VkPipelineTessellationDomainOriginStateCreateInfo` structure is included in the `pNext` chain of [VkPipelineTessellationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineTessellationStateCreateInfo.html), it controls the origin of the tessellation domain. If this structure is not present, it is as if `domainOrigin` was [VK\_TESSELLATION\_DOMAIN\_ORIGIN\_UPPER\_LEFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOriginKHR.html).

## See Also

[VK\_KHR\_maintenance2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTessellationDomainOrigin](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOrigin.html)
