[**vkGetDataGraphPipelineSessionBindPointRequirementsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDataGraphPipelineSessionBindPointRequirementsARM.html) — Get the bind point requirements of a data graph pipeline session

To determine the bind point requirements for a data graph pipeline session, call:

```c
// Provided by VK_ARM_data_graph
VkResult vkGetDataGraphPipelineSessionBindPointRequirementsARM(
    VkDevice device,
    const VkDataGraphPipelineSessionBindPointRequirementsInfoARM* pInfo,
    uint32_t* pBindPointRequirementCount,
    VkDataGraphPipelineSessionBindPointRequirementARM* pBindPointRequirements);
```

## Parameters

- `device` is the logical device that owns the data graph pipeline session.
- `pInfo` is a pointer to a [VkDataGraphPipelineSessionBindPointRequirementsInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointRequirementsInfoARM.html) structure containing parameters for the bind point requirements query.
- `pBindPointRequirementCount` is a pointer to an integer related to the number of bind points available or queried, as described below.
- `pBindPointRequirements` is either `NULL` or a pointer to an array of [VkDataGraphPipelineSessionBindPointRequirementARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointRequirementARM.html) structures.

## Description

If `pBindPointRequirements` is `NULL`, then the number of bind points associated with the data graph pipeline session is returned in `pBindPointRequirementCount`. Otherwise, `pBindPointRequirementCount` **must** point to a variable set by the user to the number of elements in the `pBindPointRequirements` array, and on return the variable is overwritten with the number of structures actually written to `pBindPointRequirements`. If `pBindPointRequirementCount` is less than the number of bind points associated with the data graph pipeline session, at most `pBindPointRequirementCount` structures will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the required bind points were returned.

### Valid Usage

- The `session` member of `pInfo` **must** have been created with `device`

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineSessionBindPointRequirementARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointRequirementARM.html), [VkDataGraphPipelineSessionBindPointRequirementsInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointRequirementsInfoARM.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
