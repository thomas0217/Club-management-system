<template>
  <div class="h-full relative">
    <!-- Loading overlay while initial data loads -->
    <div v-if="loading" class="absolute inset-0 bg-white/70 backdrop-blur-sm z-50 flex items-center justify-center">
      <div class="flex flex-col items-center gap-3">
        <svg class="w-12 h-12 text-blue-600 animate-spin" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
        </svg>
        <div class="text-sm text-slate-600">Loading events...</div>
      </div>
    </div>
  <div class="h-full flex flex-col overflow-hidden" v-if="!showEditPanel">
    <!-- Success Banner -->
    <div v-if="successMessage" class="mx-8 mt-4 p-3 bg-emerald-50 border border-emerald-200 text-emerald-700 rounded-lg flex items-center gap-2">
      <i data-lucide="check-circle" class="w-5 h-5"></i>
      {{ successMessage }}
    </div>

    <!-- Header -->
    <header class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10 shrink-0">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">Event Management</h2>
        <p class="text-slate-500 text-sm mt-1">Create and manage club events, teams, and member assignments.</p>
      </div>
      <div class="flex items-center gap-4">
        <button class="relative p-2 text-slate-400 hover:text-slate-600 transition-colors">
          <i data-lucide="bell" class="w-5 h-5"></i>
          <span class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full border border-white"></span>
        </button>
        <button v-if="canEdit" @click="openModal()" class="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors shadow-sm">
          <i data-lucide="plus-circle" class="w-4 h-4"></i>
          Add Event
        </button>
      </div>
    </header>

    <!-- Content Area -->
    <div class="flex-1 overflow-auto p-8 bg-slate-50">
      <!-- Event Cards Grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div v-for="event in filteredEvents" :key="event.id" class="bg-white rounded-xl p-5 border border-gray-200 shadow-sm hover:shadow-md transition-all group relative cursor-pointer" @click="openEditPanel(event)">
          <!-- Delete Action -->
          <div class="absolute top-4 right-4 opacity-0 group-hover:opacity-100 transition-opacity" @click.stop>
            <button v-if="canEdit" @click="confirmDeleteEvent(event)" class="p-1.5 text-slate-400 hover:text-rose-600 rounded hover:bg-rose-50" title="Delete Event">
              <svg class="w-4 h-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
              </svg>
            </button>
          </div>

          <div class="flex items-center gap-3 mb-4">
            <div class="w-2 h-10 rounded-full bg-blue-500"></div>
            <div>
              <h3 class="font-bold text-base text-slate-800">{{ event.name }}</h3>
              <span class="text-xs text-slate-400">{{ formatDate(event.event_time) }}</span>
            </div>
          </div>

          <p class="text-sm text-slate-600 mb-4 line-clamp-2">{{ event.description || 'No description' }}</p>

          <div class="flex items-center justify-between pt-3 border-t border-gray-100">
            <div class="flex flex-wrap gap-1">
              <template v-if="event.teams && event.teams.length">
                <!-- For Members, only show teams they belong to in the card preview summary -->
                <span v-for="team in (canEdit ? event.teams.slice(0, 2) : event.teams.filter(t => (t.team_users || []).some(tu => tu.user_id === authStore.user?.id)).slice(0, 2))" :key="team.id" class="text-xs bg-slate-100 text-slate-600 px-2 py-0.5 rounded-full">
                  {{ team.name.length > 8 ? team.name.slice(0, 8) + '…' : team.name }}
                </span>
                <span v-if="(canEdit ? event.teams.length : event.teams.filter(t => (t.team_users || []).some(tu => tu.user_id === authStore.user?.id)).length) > 2" class="text-xs text-slate-400">
                  +{{ (canEdit ? event.teams.length : event.teams.filter(t => (t.team_users || []).some(tu => tu.user_id === authStore.user?.id)).length) - 2 }}
                </span>
              </template>
              <span v-else class="text-xs text-slate-400">No Teams</span>
            </div>
            <span class="text-xs font-medium text-slate-500 flex items-center gap-1">
              <i data-lucide="users" class="w-3 h-3"></i>
              {{ getTotalMembers(event) }} Members
            </span>
          </div>
        </div>

        <!-- Add New Card -->
        <button v-if="canEdit" @click="openModal()" class="border-2 border-dashed border-gray-200 rounded-xl p-5 flex flex-col items-center justify-center text-slate-400 hover:border-blue-400 hover:text-blue-500 hover:bg-blue-50/30 transition-all min-h-[200px]">
          <div class="w-10 h-10 rounded-full bg-gray-50 flex items-center justify-center mb-2">
            <i data-lucide="plus" class="w-5 h-5"></i>
          </div>
          <span class="text-sm font-medium">Create New Event</span>
        </button>
      </div>
    </div>

    <!-- Create Modal -->
    <Transition name="fade">
      <div v-if="showModal" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4">
        <div class="bg-white rounded-xl shadow-2xl w-full max-w-md overflow-hidden" @click.stop>
          <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
            <h3 class="font-bold text-lg text-slate-800">{{ isEditing ? 'Edit Event' : 'Create Event' }}</h3>
            <button @click="closeModal" class="text-slate-400 hover:text-slate-600 transition-colors p-1">
              <svg class="w-5 h-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
          <form @submit.prevent="saveEvent" class="p-6 space-y-4">
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Event Name</label>
              <input v-model="form.name" type="text" required class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Description</label>
              <textarea v-model="form.description" rows="3" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm"></textarea>
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Duration</label>
              <div class="grid grid-cols-2 gap-3">
                <div>
                  <label class="block text-xs text-slate-400 mb-1">Start Time</label>
                  <input type="datetime-local" v-model="form.start_time" required class="w-full px-3 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                </div>
                <div>
                  <label class="block text-xs text-slate-400 mb-1">End Time</label>
                  <input type="datetime-local" v-model="form.end_time" class="w-full px-3 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                </div>
              </div>
            </div>
            <p class="text-xs text-slate-400 italic">
              Manage teams and members after creating the event using the 'Edit' function.
            </p>
            <div class="pt-4 flex gap-3">
              <button type="button" @click="closeModal" class="flex-1 py-2.5 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">Cancel</button>
              <button type="submit" class="flex-1 py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors">
                Save
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>

    <!-- Delete Confirmation Modal -->
    <Transition name="fade">
      <div v-if="showDeleteConfirm" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4">
        <div class="bg-white rounded-xl shadow-2xl w-full max-w-sm overflow-hidden" @click.stop>
          <div class="p-6 text-center">
            <div class="w-12 h-12 bg-rose-100 rounded-full flex items-center justify-center mx-auto mb-4">
              <svg class="w-6 h-6 text-rose-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
              </svg>
            </div>
            <h3 class="font-bold text-lg text-slate-800 mb-2">Delete this event?</h3>
            <p class="text-sm text-slate-500 mb-6">Deleting "{{ eventToDelete?.name }}" cannot be undone. All related teams and member data will also be deleted.</p>
            <div class="flex gap-3">
              <button @click="cancelDelete" class="flex-1 py-2.5 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">Cancel</button>
              <button @click="executeDelete" class="flex-1 py-2.5 bg-rose-600 text-white rounded-lg font-medium hover:bg-rose-700 shadow-sm transition-colors">Confirm Delete</button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </div>

  <!-- Edit Event Panel (New Tabbed Design) -->
  <div v-else class="h-full flex flex-col overflow-hidden">
    <!-- Edit Panel Header -->
    <header class="bg-white border-b border-gray-200 px-8 py-4 flex items-center justify-between shadow-sm z-10 shrink-0 h-16">
      <div class="flex items-center gap-2 text-sm text-slate-500">
        <button @click="confirmGoBack" class="hover:text-slate-800 cursor-pointer flex items-center gap-1">
          <svg class="w-4 h-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" />
          </svg>
          Event List
        </button>
        <svg class="w-4 h-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
          <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" />
        </svg>
        <span class="font-bold text-slate-800">{{ form.name }}</span>
      </div>
      <div class="flex items-center gap-3">
        <button @click="confirmGoBack" class="px-4 py-2 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">
          Back
        </button>
        <button v-if="canEdit" @click="saveEvent" :disabled="isSaving" class="px-4 py-2 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors flex items-center gap-2 disabled:bg-blue-400">
          <svg v-if="isSaving" class="w-4 h-4 animate-spin" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          {{ isSaving ? 'Saving...' : 'Save Changes' }}
        </button>
      </div>
    </header>

    <!-- Edit Panel Body -->
    <div class="flex-1 flex overflow-hidden">
      <!-- Left Panel: Event Info -->
      <div class="w-80 bg-white border-r border-gray-200 flex flex-col overflow-y-auto shrink-0">
        <div class="p-6 space-y-6">
          <div>
            <h3 class="text-sm font-bold text-slate-800 mb-4 flex items-center gap-2">
              <i data-lucide="info" class="w-4 h-4 text-blue-500"></i>
              Basic Info
            </h3>
            <div class="space-y-4">
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">Event Name</label>
                <input v-model="form.name" type="text" :readonly="!canEdit" :class="canEdit ? 'bg-slate-50' : 'bg-transparent border-transparent cursor-default px-0 font-bold text-slate-900'" class="w-full px-3 py-2 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm font-medium transition-all">
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">Description</label>
                <textarea v-model="form.description" rows="3" :readonly="!canEdit" :class="canEdit ? 'bg-slate-50' : 'bg-transparent border-transparent cursor-default px-0 text-slate-600'" class="w-full px-3 py-2 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm transition-all"></textarea>
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">Duration</label>
                <div class="space-y-2">
                  <div>
                    <label class="block text-[10px] text-slate-400 mb-1">Start Time</label>
                    <input type="datetime-local" v-model="form.start_time" :readonly="!canEdit" :class="canEdit ? 'bg-slate-50' : 'bg-transparent border-transparent cursor-default px-0 text-slate-600'" class="w-full px-3 py-2 border border-gray-200 rounded-lg text-sm focus:ring-2 focus:ring-blue-500 outline-none transition-all">
                  </div>
                  <div>
                    <label class="block text-[10px] text-slate-400 mb-1">End Time</label>
                    <input type="datetime-local" v-model="form.end_time" :readonly="!canEdit" :class="canEdit ? 'bg-slate-50' : 'bg-transparent border-transparent cursor-default px-0 text-slate-600'" class="w-full px-3 py-2 border border-gray-200 rounded-lg text-sm focus:ring-2 focus:ring-blue-500 outline-none transition-all">
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div v-if="canEdit" class="pt-6 border-t border-gray-100">
            <h3 class="text-sm font-bold text-slate-800 mb-4 flex items-center gap-2">
              <i data-lucide="pie-chart" class="w-4 h-4 text-emerald-500"></i>
              Budget Overview
            </h3>
            <div class="p-4 bg-slate-50 rounded-xl border border-gray-100">
              <div class="flex justify-between items-end mb-2">
                <span class="text-xs text-slate-500 font-medium">Total Usage</span>
                <div class="text-right">
                  <span class="text-lg font-bold" :class="totalUsagePercent > 100 ? 'text-red-600' : 'text-slate-800'">
                    ${{ totalSpent.toLocaleString() }} / ${{ totalBudget.toLocaleString() }}
                  </span>
                </div>
              </div>
              
              <!-- Progress bar showing overall usage -->
              <div class="w-full bg-gray-200 rounded-full h-2 mb-3 overflow-hidden">
                <div 
                  :class="totalUsagePercent > 100 ? 'bg-red-500' : totalUsagePercent > 80 ? 'bg-orange-500' : 'bg-blue-500'"
                  class="h-2 rounded-full transition-all duration-300"
                  :style="{ width: Math.min(totalUsagePercent, 100) + '%' }"
                ></div>
              </div>
              
              <div class="flex justify-between text-[10px] text-slate-400">
                <span>{{ form.teams.length }} Teams</span>
                <span>{{ allEventMembers.length }} Members</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Panel: Workspace (Teams & Members) -->
      <div class="flex-1 flex flex-col bg-slate-50/50 min-w-0">
        
        <!-- Tab Navigation -->
        <div class="bg-white border-b border-gray-200 px-8 pt-4 pb-0 flex items-center justify-between">
          <div class="flex space-x-6">
            <button 
              @click="activeTab = 'teams'"
              :class="activeTab === 'teams' ? 'border-blue-600 text-blue-600' : 'border-transparent text-slate-500 hover:text-slate-700 hover:border-gray-300'"
              class="pb-4 px-1 border-b-2 font-medium text-sm flex items-center gap-2 transition-all"
            >
              <i data-lucide="layout-grid" class="w-4 h-4"></i>
              Teams
            </button>
            <button 
              @click="activeTab = 'members'"
              :class="activeTab === 'members' ? 'border-blue-600 text-blue-600' : 'border-transparent text-slate-500 hover:text-slate-700 hover:border-gray-300'"
              class="pb-4 px-1 border-b-2 font-medium text-sm flex items-center gap-2 transition-all"
            >
              <i data-lucide="users-2" class="w-4 h-4"></i>
              Members
            </button>
          </div>
          <div class="pb-2">
            <div class="relative" v-if="activeTab === 'members'">
              <i data-lucide="search" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 w-4 h-4"></i>
              <input 
                type="text" 
                v-model="memberSearch"
                placeholder="Search members/teams..." 
                class="pl-9 pr-4 py-1.5 bg-gray-100 border border-transparent focus:bg-white focus:border-blue-300 rounded-md text-sm outline-none transition-all w-64"
              >
            </div>
          </div>
        </div>

        <!-- Content Area -->
        <div class="flex-1 overflow-y-auto p-8">
          
          <!-- TAB: Teams -->
          <Transition name="fade" mode="out-in">
            <div v-if="activeTab === 'teams'" class="max-w-6xl mx-auto" key="teams">
              <div class="flex justify-between items-end mb-6">
                <div>
                  <h2 class="text-lg font-bold text-slate-800">Team List</h2>
                  <p class="text-sm text-slate-500">{{ canEdit ? 'Define functional groups and budget limits.' : 'View team assignments.' }}</p>
                </div>
                <button v-if="canEdit" @click="openTeamModal" class="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 text-slate-700 rounded-lg hover:bg-gray-50 transition-colors shadow-sm text-sm font-medium">
                  <i data-lucide="plus" class="w-4 h-4"></i> Add Team
                </button>
              </div>

              <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
                <div v-for="(team, index) in filteredTeams" :key="team.id || index" class="bg-white rounded-xl p-5 border border-gray-200 shadow-sm hover:shadow-md transition-all group relative">
                  <!-- Delete Action -->
                  <div v-if="canEdit" class="absolute top-4 right-4 opacity-0 group-hover:opacity-100 transition-opacity">
                    <button @click.stop="confirmDeleteTeam(index)" class="p-1.5 text-slate-400 hover:text-rose-600 rounded hover:bg-rose-50" title="Delete Team">
                      <svg class="w-4 h-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                      </svg>
                    </button>
                  </div>

                  <div class="flex items-center gap-3 mb-4">
                    <div :class="`w-2 h-10 rounded-full ${getTeamColorBg(index)}`"></div>
                    <div class="flex-1 min-w-0">
                      <input v-model="team.name" :readonly="!canEdit" placeholder="Team Name" :class="canEdit ? 'border-b border-transparent hover:border-gray-200 focus:border-blue-500' : 'border-none cursor-default pb-2'" class="text-base font-bold text-slate-800 bg-transparent outline-none w-full pb-1 transition-all">
                      <span class="text-xs text-slate-400 font-mono">ID: {{ team.id || 'new' }}</span>
                    </div>
                  </div>

                  <div v-if="canEdit" class="bg-slate-50 rounded-lg p-3 mb-4 border border-slate-100">
                    <div class="flex justify-between items-center mb-1">
                      <span class="text-xs text-slate-500 font-medium">Budget</span>
                      <div class="text-right">
                        <span class="text-sm font-bold text-slate-800">
                          ${{ (team.budget_status?.total_spent || 0).toLocaleString() }} / 
                          ${{ (team.budget || 0).toLocaleString() }}
                        </span>
                      </div>
                    </div>
                    
                    <!-- Progress bar with gray track background -->
                    <div class="w-full bg-gray-200 rounded-full h-2 mb-2 overflow-hidden">
                      <div 
                        :class="getTeamProgressBarClass(team, index)" 
                        class="h-2 rounded-full transition-all duration-300"
                        :style="{ width: getTeamUsagePercent(team) + '%' }"
                      >
                      </div>
                    </div>
                    
                    <!-- Warning indicator for over-budget -->
                    <div v-if="getTeamBudgetStatus(team) === 'danger'" class="flex items-center gap-1 text-xs text-red-600 font-medium mt-1 mb-2">
                      <svg class="w-3 h-3" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                      </svg>
                      Over Budget!
                    </div>
                    
                    <div class="relative">
                      <span class="absolute left-2 top-1/2 -translate-y-1/2 text-slate-500 text-sm">$</span>
                      <input type="number" v-model.number="team.budget" min="0" class="w-full pl-6 pr-2 py-1.5 bg-white border border-gray-200 rounded text-sm font-bold text-slate-800 focus:ring-2 focus:ring-blue-500 outline-none">
                    </div>
                  </div>

                  <div class="flex items-center justify-between pt-2">
                    <div class="flex -space-x-2">
                      <template v-for="tu in (team.team_users || []).slice(0, 3)" :key="tu.user_id">
                        <div class="w-6 h-6 rounded-full bg-slate-200 border-2 border-white flex items-center justify-center text-[10px] text-slate-600">
                          {{ getUserInitial(tu.user_id) }}
                        </div>
                      </template>
                    </div>
                    <span class="text-xs font-medium text-slate-500 flex items-center gap-1">
                      <i data-lucide="users" class="w-3 h-3"></i> {{ team.team_users?.length || 0 }} Members
                    </span>
                  </div>
                </div>
                
                <!-- Add New Card -->
                <button v-if="canEdit" @click="openTeamModal" class="border-2 border-dashed border-gray-200 rounded-xl p-5 flex flex-col items-center justify-center text-slate-400 hover:border-blue-400 hover:text-blue-500 hover:bg-blue-50/30 transition-all min-h-[160px]">
                  <div class="w-10 h-10 rounded-full bg-gray-50 flex items-center justify-center mb-2">
                    <i data-lucide="plus" class="w-5 h-5"></i>
                  </div>
                  <span class="text-sm font-medium">Create New Team</span>
                </button>
              </div>
            </div>

            <!-- TAB: Members -->
            <div v-else class="max-w-6xl mx-auto" key="members">
              <div class="flex justify-between items-end mb-6">
                <div>
                  <h2 class="text-lg font-bold text-slate-800">Member Assignment Matrix</h2>
                  <p class="text-sm text-slate-500">{{ canEdit ? 'Manage member roles. Click + to add to a new team.' : 'View member assignments.' }}</p>
                </div>
                <div v-if="canEdit" class="relative">
                  <button @click="showAddMemberModal = !showAddMemberModal" class="flex items-center gap-2 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors shadow-sm text-sm font-medium">
                    <svg class="w-4 h-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M18 9v3m0 0v3m0-3h3m-3 0h-3m-2-5a4 4 0 11-8 0 4 4 0 018 0zM3 20a6 6 0 0112 0v1H3v-1z" />
                    </svg>
                    Add Member
                  </button>
                  <!-- Add Member Dropdown -->
                  <div v-if="showAddMemberModal" class="absolute right-0 top-full mt-2 w-64 bg-white rounded-lg shadow-xl border border-gray-100 z-50 p-2 max-h-64 overflow-y-auto">
                    <div class="text-xs font-semibold text-slate-400 px-2 py-1 uppercase">Select Member to Add</div>
                    <button 
                      v-for="user in availableUsersToAdd" 
                      :key="user.id"
                      @click="addMemberToEvent(user.id)"
                      class="w-full text-left px-2 py-2 text-sm text-slate-700 hover:bg-blue-50 hover:text-blue-700 rounded flex items-center gap-2"
                    >
                      <div class="w-7 h-7 rounded-full bg-slate-800 text-white flex items-center justify-center text-xs font-bold">
                        {{ user.name.charAt(0) }}
                      </div>
                      <div>
                        <div class="font-medium">{{ user.name }}</div>
                        <div class="text-xs text-slate-400">{{ user.school || '-' }}</div>
                      </div>
                    </button>
                    <div v-if="availableUsersToAdd.length === 0" class="px-2 py-3 text-xs text-slate-400 italic text-center">
                      All members have been added.
                    </div>
                  </div>
                  <div v-if="showAddMemberModal" @click="showAddMemberModal = false" class="fixed inset-0 z-40"></div>
                </div>
              </div>

              <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-visible">
                <table class="w-full text-left border-collapse overflow-visible">
                  <thead>
                    <tr class="bg-gray-50 border-b border-gray-200">
                      <th class="px-6 py-4 text-xs font-semibold text-slate-500 uppercase tracking-wider w-1/4">Member</th>
                      <th class="px-6 py-4 text-xs font-semibold text-slate-500 uppercase tracking-wider">
                        Teams / Roles (Tags)
                      </th>
                      <th v-if="canEdit" class="px-6 py-4 text-xs font-semibold text-slate-500 uppercase tracking-wider w-16 text-center">Settings</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-100">
                    <tr v-for="user in filteredEventMembers" :key="user.id" class="hover:bg-blue-50/20 transition-colors group">
                      <td class="px-6 py-4">
                        <div class="flex items-center gap-3">
                          <div class="w-9 h-9 rounded-full bg-slate-800 text-white flex items-center justify-center font-bold text-sm">
                            {{ user.name.charAt(0) }}
                          </div>
                          <div>
                            <div class="font-bold text-sm text-slate-800">{{ user.name }}</div>
                            <div class="text-xs text-slate-500">{{ user.school || '-' }}</div>
                          </div>
                        </div>
                      </td>
                      <td class="px-6 py-4 overflow-visible">
                        <div class="flex flex-wrap items-center gap-2">
                          <template v-for="({ team, originalIndex }) in getUserTeams(user.id)" :key="team.id || originalIndex">
                            <div :class="`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium border transition-all cursor-default ${getTeamTagStyle(originalIndex)}`">
                              {{ team.name || 'Unnamed Team' }}
                              <button v-if="canEdit" @click.stop="removeUserFromTeam(user.id, originalIndex)" class="w-4 h-4 rounded-full hover:bg-black/10 flex items-center justify-center transition-colors">
                                <svg class="w-3 h-3" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                  <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
                                </svg>
                              </button>
                            </div>
                          </template>
                          
                          <!-- Add Role Button -->
                          <div v-if="canEdit" class="relative inline-block">
                            <button 
                              @click.stop="toggleRoleDropdown(user.id)"
                              class="w-7 h-7 rounded-full border border-dashed border-gray-300 flex items-center justify-center text-slate-400 hover:text-blue-600 hover:border-blue-400 hover:bg-blue-50 transition-all"
                              title="Add Role"
                            >
                              <svg class="w-3.5 h-3.5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M12 4v16m8-8H4" />
                              </svg>
                            </button>
                            
                            <!-- Dropdown - positioned above to avoid cutoff -->
                            <div v-if="activeDropdown === user.id" class="absolute left-0 bottom-full mb-2 w-48 bg-white rounded-lg shadow-xl border border-gray-100 z-[100] p-1">
                              <div class="text-xs font-semibold text-slate-400 px-2 py-1 uppercase">Add to Team</div>
                              <button 
                                v-for="({ team: availTeam, originalIndex: availIdx }) in getAvailableTeamsForUser(user.id)" 
                                :key="availTeam.id || availIdx"
                                @click.stop="addUserToTeam(user.id, availIdx)"
                                class="w-full text-left px-2 py-1.5 text-sm text-slate-700 hover:bg-blue-50 hover:text-blue-700 rounded flex items-center gap-2"
                              >
                                <div :class="`w-2 h-2 rounded-full ${getTeamColorBg(availIdx)}`"></div>
                                {{ availTeam.name || 'Unnamed Team' }}
                              </button>
                              <div v-if="getAvailableTeamsForUser(user.id).length === 0" class="px-2 py-2 text-xs text-slate-400 italic text-center">
                                Joined all teams
                              </div>
                            </div>
                            <!-- Click outside overlay to close -->
                            <div v-if="activeDropdown === user.id" @click="activeDropdown = null" class="fixed inset-0 z-40"></div>
                          </div>
                        </div>
                      </td>
                      <td v-if="canEdit" class="px-6 py-4 text-center relative">
                        <button @click.stop="toggleUserSettings(user.id)" class="text-slate-400 hover:text-slate-600 p-1 rounded hover:bg-gray-100">
                          <svg class="w-4 h-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                            <path stroke-linecap="round" stroke-linejoin="round" d="M5 12h.01M12 12h.01M19 12h.01M6 12a1 1 0 11-2 0 1 1 0 012 0zm7 0a1 1 0 11-2 0 1 1 0 012 0zm7 0a1 1 0 11-2 0 1 1 0 012 0z" />
                          </svg>
                        </button>
                        <!-- User Settings Dropdown - positioned above to avoid cutoff for last row -->
                        <div v-if="showUserSettings === user.id" class="absolute right-0 bottom-full mb-1 w-40 bg-white rounded-lg shadow-xl border border-gray-100 z-[100] p-1">
                          <button 
                            @click.stop="removeUserFromEvent(user.id)"
                            class="w-full text-left px-3 py-2 text-sm text-rose-600 hover:bg-rose-50 rounded flex items-center gap-2"
                          >
                            <svg class="w-4 h-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                              <path stroke-linecap="round" stroke-linejoin="round" d="M13 7a4 4 0 11-8 0 4 4 0 018 0zM9 14a6 6 0 00-6 6v1h12v-1a6 6 0 00-6-6zM21 12h-6" />
                            </svg>
                            Remove Member
                          </button>
                        </div>
                        <div v-if="showUserSettings === user.id" @click="showUserSettings = null" class="fixed inset-0 z-40"></div>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </Transition>

        </div>
      </div>
    </div>
  </div>

  <!-- Back Confirmation Modal -->
  <Transition name="fade">
    <div v-if="showBackConfirm" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4" @click.stop.prevent="cancelGoBack">
      <div class="bg-white rounded-xl shadow-2xl w-full max-w-sm overflow-hidden" @click.stop.prevent>
        <div class="p-6 text-center">
          <div class="w-12 h-12 bg-amber-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <svg class="w-6 h-6 text-amber-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
            </svg>
          </div>
          <h3 class="font-bold text-lg text-slate-800 mb-2">Leave editing?</h3>
          <p class="text-sm text-slate-500 mb-6">You have unsaved changes. Leaving will discard these changes.</p>
          <div class="flex gap-3">
            <button @click.stop.prevent="cancelGoBack" class="flex-1 py-2.5 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">Keep Editing</button>
            <button @click.stop.prevent="executeGoBack" class="flex-1 py-2.5 bg-amber-600 text-white rounded-lg font-medium hover:bg-amber-700 shadow-sm transition-colors">Discard Changes</button>
          </div>
        </div>
      </div>
    </div>
  </Transition>

  <!-- Team Delete Confirmation Modal -->
  <Transition name="fade">
    <div v-if="showTeamDeleteConfirm" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-[60] flex items-center justify-center p-4" @click.stop.prevent="cancelDeleteTeam">
      <div class="bg-white rounded-xl shadow-2xl w-full max-w-sm overflow-hidden" @click.stop.prevent>
        <div class="p-6 text-center">
          <div class="w-12 h-12 bg-rose-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <svg class="w-6 h-6 text-rose-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
            </svg>
          </div>
          <h3 class="font-bold text-lg text-slate-800 mb-2">Delete this team?</h3>
          <p class="text-sm text-slate-500 mb-6">Deleting team "{{ teamToDelete !== null ? form.teams[teamToDelete]?.name || 'Unnamed Team' : '' }}" will remove all its members.</p>
          <div class="flex gap-3">
            <button @click.stop.prevent="cancelDeleteTeam" class="flex-1 py-2.5 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">Cancel</button>
            <button @click.stop.prevent="executeDeleteTeam" class="flex-1 py-2.5 bg-rose-600 text-white rounded-lg font-medium hover:bg-rose-700 shadow-sm transition-colors">Confirm Delete</button>
          </div>
        </div>
      </div>
    </div>
  </Transition>

  <!-- Add Team Modal -->
  <Transition name="fade">
    <div v-if="showTeamModal" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-[70] flex items-center justify-center p-4" @click.stop.prevent="closeTeamModal">
      <div class="bg-white rounded-xl shadow-2xl w-full max-w-md overflow-hidden" @click.stop>
        <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
          <h3 class="font-bold text-lg text-slate-800">Add Team</h3>
          <button @click="closeTeamModal" class="text-slate-400 hover:text-slate-600 transition-colors">
            <svg class="w-5 h-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
        <form @submit.prevent="saveTeamFromModal" class="p-6 space-y-4">
          <div>
            <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Team Name</label>
            <input v-model="teamForm.name" type="text" required placeholder="e.g., Venue Team, Design Team" class="w-full px-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Budget Limit</label>
            <div class="relative">
              <span class="absolute left-4 top-1/2 -translate-y-1/2 text-slate-400 text-sm">NT$</span>
              <input v-model.number="teamForm.budget" type="number" min="0" step="100" class="w-full pl-12 pr-4 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
            </div>
          </div>
          <p class="text-xs text-slate-400 italic">
            Team members can be added via the 'Members' tab after creation.
          </p>
          <div class="pt-4 flex gap-3">
            <button type="button" @click="closeTeamModal" class="flex-1 py-2.5 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">Cancel</button>
            <button type="submit" class="flex-1 py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors">
              Add Team
            </button>
          </div>
        </form>
      </div>
    </div>
  </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, watch, nextTick } from 'vue';
import api from '../api/axios';
import type { Event, Team, User, TeamUser, Reimbursement } from '../types';
import { useAuthStore } from '../stores/auth';
import { useLucideIcons } from '../composables/useLucideIcons';
import Swal from 'sweetalert2';

const { initIcons } = useLucideIcons();

const events = ref<Event[]>([]);
const loading = ref<boolean>(true);
const users = ref<User[]>([]);
const reimbursements = ref<Reimbursement[]>([]);
const successMessage = ref('');
const showModal = ref(false);
const showEditPanel = ref(false);
const editingId = ref<number | null>(null);
const authStore = useAuthStore();

// New state for tabbed interface
const activeTab = ref<'teams' | 'members'>('teams');
const activeDropdown = ref<number | null>(null);
const memberSearch = ref('');
const isSaving = ref(false);

// Confirmation dialogs
const showBackConfirm = ref(false);
const showTeamDeleteConfirm = ref(false);
const teamToDelete = ref<number | null>(null);
const showUserSettings = ref<number | null>(null);
const showAddMemberModal = ref(false);

// Team Modal
const showTeamModal = ref(false);
const teamForm = ref({
  name: '',
  budget: 0
});

// Team colors palette
const teamColors = [
  { bg: 'bg-indigo-500', bgLight: 'bg-indigo-100', text: 'text-indigo-700', border: 'border-indigo-200' },
  { bg: 'bg-emerald-500', bgLight: 'bg-emerald-100', text: 'text-emerald-700', border: 'border-emerald-200' },
  { bg: 'bg-amber-500', bgLight: 'bg-amber-100', text: 'text-amber-700', border: 'border-amber-200' },
  { bg: 'bg-rose-500', bgLight: 'bg-rose-100', text: 'text-rose-700', border: 'border-rose-200' },
  { bg: 'bg-cyan-500', bgLight: 'bg-cyan-100', text: 'text-cyan-700', border: 'border-cyan-200' },
  { bg: 'bg-purple-500', bgLight: 'bg-purple-100', text: 'text-purple-700', border: 'border-purple-200' },
  { bg: 'bg-orange-500', bgLight: 'bg-orange-100', text: 'text-orange-700', border: 'border-orange-200' },
];

interface TeamForm extends Omit<Team, 'id' | 'event_id'> {
  id?: number;
  event_id?: number;
  team_users: TeamUser[];
}

const form = ref({
  name: '',
  description: '',
  start_time: '',
  end_time: '',
  teams: [] as TeamForm[],
});

const isEditing = computed(() => !!editingId.value);
const canEdit = computed(() => {
  const role = authStore.user?.role?.name;
  return role === 'Admin' || role === 'Superuser';
});

const filteredEvents = computed(() => {
  if (canEdit.value) return events.value;
  const currentUserId = authStore.user?.id;
  if (!currentUserId) return [];
  
  // Filter events to only show those where the member belongs to at least one team
  return events.value.filter(event => 
    event.teams && event.teams.some(team => 
      (team.team_users || []).some(tu => tu.user_id === currentUserId)
    )
  );
});

const filteredTeams = computed(() => {
  if (canEdit.value) return form.value.teams;
  const currentUserId = authStore.user?.id;
  if (!currentUserId) return [];
  
  // Filter teams in the edit panel to only show those the current user belongs to
  return form.value.teams.filter(team => 
    (team.team_users || []).some(tu => tu.user_id === currentUserId)
  );
});

const totalBudget = computed(() => {
  return form.value.teams.reduce((sum, t) => sum + (t.budget || 0), 0);
});

// Get all unique members across all teams
const allEventMembers = computed(() => {
  const userIds = new Set<number>();
  form.value.teams.forEach(team => {
    (team.team_users || []).forEach(tu => {
      userIds.add(tu.user_id);
    });
  });
  return users.value.filter(u => userIds.has(u.id));
});

// Filtered users for member search (only event members, search by name, school, or team name)
// For Member role: only show users in teams that the current user belongs to
const filteredEventMembers = computed(() => {
  let eventMembers = allEventMembers.value;
  
  // If user is Member role (not Admin/Superuser), filter to only show members in their teams
  if (!canEdit.value && authStore.user?.id) {
    const currentUserId = authStore.user.id;
    // Get team IDs that the current user belongs to
    const myTeamIndices = new Set<number>();
    form.value.teams.forEach((team, idx) => {
      if ((team.team_users || []).some(tu => tu.user_id === currentUserId)) {
        myTeamIndices.add(idx);
      }
    });
    // Filter to only show members who are in at least one of my teams
    eventMembers = eventMembers.filter(u => {
      return form.value.teams.some((team, idx) => 
        myTeamIndices.has(idx) && (team.team_users || []).some(tu => tu.user_id === u.id)
      );
    });
  }
  
  if (!memberSearch.value.trim()) return eventMembers;
  const search = memberSearch.value.toLowerCase();
  return eventMembers.filter(u => {
    // Search by user name or school
    if (u.name.toLowerCase().includes(search) || (u.school || '').toLowerCase().includes(search)) {
      return true;
    }
    // Search by team/role names the user belongs to
    const userTeamNames = form.value.teams
      .filter(team => (team.team_users || []).some(tu => tu.user_id === u.id))
      .map(team => (team.name || '').toLowerCase());
    return userTeamNames.some(name => name.includes(search));
  });
});

// Available users to add (users not yet in any team)
const availableUsersToAdd = computed(() => {
  const eventMemberIds = new Set(allEventMembers.value.map(u => u.id));
  return users.value.filter(u => !eventMemberIds.has(u.id));
});

// Budget usage calculations
const totalSpent = computed(() => {
  return form.value.teams.reduce((sum, t) => 
    sum + (t.budget_status?.total_spent || 0), 0
  );
});

const totalUsagePercent = computed(() => {
  if (!totalBudget.value || totalBudget.value === 0) return 0;
  return (totalSpent.value / totalBudget.value) * 100;
});

// Helper functions

function getTeamUsagePercent(team: TeamForm): number {
  if (!team.budget || team.budget === 0) return 0;
  const spent = team.budget_status?.total_spent || 0;
  return Math.min((spent / team.budget) * 100, 100);
}

function getTeamBudgetStatus(team: TeamForm): 'normal' | 'warning' | 'danger' {
  const percent = getTeamUsagePercent(team);
  if (percent > 100) return 'danger';  // Over budget
  if (percent > 80) return 'warning';  // Near limit
  return 'normal';
}

function getTeamProgressBarClass(team: TeamForm, index: number): string {
  const status = getTeamBudgetStatus(team);
  switch(status) {
    case 'danger': return 'bg-red-500';
    case 'warning': return 'bg-orange-500';
    default: return getTeamColorBg(index);  // Use team color
  }
}


function getTeamColorBg(index: number): string {
  const color = teamColors[index % teamColors.length];
  return color?.bg || 'bg-slate-500';
}

function getTeamTagStyle(teamIndex: number): string {
  const color = teamColors[teamIndex % teamColors.length];
  if (!color) return 'bg-gray-100 text-gray-600 border-gray-200';
  return `${color.bgLight} ${color.text} ${color.border}`;
}

function getUserInitial(userId: number) {
  const user = users.value.find(u => u.id === userId);
  return user ? user.name.charAt(0) : '?';
}

function getUserTeams(userId: number) {
  return form.value.teams
    .map((team, originalIndex) => ({ team, originalIndex }))
    .filter(({ team }) => (team.team_users || []).some(tu => tu.user_id === userId));
}

function getAvailableTeamsForUser(userId: number) {
  const userTeamIndices = new Set(
    form.value.teams
      .map((team, idx) => ({ team, idx }))
      .filter(({ team }) => (team.team_users || []).some(tu => tu.user_id === userId))
      .map(({ idx }) => idx)
  );
  return form.value.teams
    .map((team, originalIndex) => ({ team, originalIndex }))
    .filter(({ originalIndex }) => !userTeamIndices.has(originalIndex));
}

function toggleRoleDropdown(userId: number) {
  activeDropdown.value = activeDropdown.value === userId ? null : userId;
}

function addUserToTeam(userId: number, teamIndex: number) {
  const team = form.value.teams[teamIndex];
  if (!team) return;
  if (!team.team_users) team.team_users = [];
  if (!team.team_users.some(tu => tu.user_id === userId)) {
    team.team_users.push({
      team_id: team.id || 0,
      user_id: userId,
    });
  }
  activeDropdown.value = null;
}

function removeUserFromTeam(userId: number, teamIndex: number) {
  const team = form.value.teams[teamIndex];
  if (!team) return;

  // Step 1: Check locally if user has blocking reimbursements (only for saved teams)
  if (team.id && hasBlockingReimbursements(userId, team.id)) {
    const userName = users.value.find(u => u.id === userId)?.name || 'This user';
    Swal.fire({
      title: 'Unable to Remove Member',
      text: `${userName} has Approved or Paid reimbursements. Please revert these records before removing the member.`,
      icon: 'warning',
      confirmButtonText: 'OK',
      buttonsStyling: false,
      customClass: {
        popup: 'rounded-2xl shadow-2xl',
        confirmButton: 'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
      },
    });
    return; // Abort deletion
  }

  // Step 2: No blocking records, just update local state
  // Actual DB sync happens when user clicks "Save Changes"
  if (team.team_users) {
    team.team_users = team.team_users.filter(tu => tu.user_id !== userId);
  }
}

// Watch for tab changes to reinit icons
watch(activeTab, async () => {
  await nextTick();
  initIcons();
});

onMounted(async () => {
  loading.value = true;
  try {
    await Promise.all([fetchEvents(), fetchUsers(), fetchReimbursements()]);
  } finally {
    loading.value = false;
  }
});

async function fetchEvents() {
  try {
    const res = await api.get('/events');
    events.value = res.data;
  } catch (err) {
    console.error('Failed to fetch events', err);
  }
}

async function fetchUsers() {
  try {
    const res = await api.get('/users');
    users.value = res.data;
  } catch (err) {
    console.error('Failed to fetch users', err);
  }
}

async function fetchReimbursements() {
  try {
    const res = await api.get('/reimbursements');
    reimbursements.value = res.data;
  } catch (err) {
    console.error('Failed to fetch reimbursements', err);
  }
}

// Check if user has blocking reimbursements (Approved/Paid) in a specific team
function hasBlockingReimbursements(userId: number, teamId: number): boolean {
  return reimbursements.value.some(
    r => r.adder_id === userId && r.team_id === teamId && (r.status === 'Approved' || r.status === 'Paid')
  );
}

function formatDate(dateString: string) {
  if (!dateString) return '';
  return new Date(dateString).toLocaleString('zh-TW');
}

function getTotalMembers(event: Event) {
  if (!event.teams) return 0;
  const userIds = new Set<number>();
  event.teams.forEach(t => {
    (t.team_users || []).forEach(tu => userIds.add(tu.user_id));
  });
  return userIds.size;
}

function openModal(event?: Event) {
  if (event) {
    editingId.value = event.id;
    const date = new Date(event.event_time);
    const offset = date.getTimezoneOffset() * 60000;
    const localISOTime = (new Date(date.getTime() - offset)).toISOString().slice(0, 16);
    
    const teams = event.teams?.map(t => ({
      ...t,
      team_users: t.team_users ? [...t.team_users] : []
    })) || [];

    form.value = {
      name: event.name,
      description: event.description,
      start_time: localISOTime,
      end_time: localISOTime,
      teams: teams,
    };
  } else {
    editingId.value = null;
    form.value = {
      name: '',
      description: '',
      start_time: '',
      end_time: '',
      teams: [],
    };
  }
  showModal.value = true;
}

function closeModal() {
  showModal.value = false;
  editingId.value = null;
}

function openTeamModal() {
  teamForm.value = {
    name: '',
    budget: 0
  };
  showTeamModal.value = true;
}

function closeTeamModal() {
  showTeamModal.value = false;
  teamForm.value = { name: '', budget: 0 };
}

function saveTeamFromModal() {
  form.value.teams.push({
    name: teamForm.value.name || 'Unnamed Team',
    budget: teamForm.value.budget || 0,
    team_users: []
  });
  closeTeamModal();
}



async function fetchTeamBudgetStatus(teamId: number) {
  try {
    const res = await api.get(`/teams/${teamId}/budget-status`);
    return res.data;
  } catch (err) {
    console.error(`Failed to fetch budget status for team ${teamId}`, err);
    return null;
  }
}

async function openEditPanel(event: Event) {
  // Fetch fresh reimbursements data each time an event is opened
  await fetchReimbursements();
  
  openModal(event);
  showModal.value = false;
  showEditPanel.value = true;
  activeTab.value = 'teams';
  
  // Fetch budget status for all teams
  if (form.value.teams && form.value.teams.length > 0) {
    for (const team of form.value.teams) {
      if (team.id) {
        const budgetStatus = await fetchTeamBudgetStatus(team.id);
        if (budgetStatus) {
          team.budget_status = {
            total_spent: budgetStatus.total_spent,
            total_approved: budgetStatus.total_approved,
            total_pending: budgetStatus.total_pending
          };
        }
      }
    }
  }
}



async function saveEvent() {
  isSaving.value = true;
  try {
    const eventPayload = {
      name: form.value.name,
      description: form.value.description,
      event_time: form.value.start_time ? new Date(form.value.start_time).toISOString() : new Date().toISOString(),
    };

    let eventId = editingId.value;

    if (isEditing.value && eventId) {
      await api.put(`/events/${eventId}`, eventPayload);
      
      const originalEvent = events.value.find(e => e.id === eventId);
      const originalTeams = originalEvent?.teams || [];
      
      const currentTeamIds = form.value.teams.map(t => t.id).filter(id => id);
      const teamsToDelete = originalTeams.filter(t => !currentTeamIds.includes(t.id));
      for (const t of teamsToDelete) {
        await api.delete(`/teams/${t.id}`);
      }

      for (const team of form.value.teams) {
        let teamId = team.id;
        const teamPayload = {
          name: team.name,
          budget: team.budget,
          event_id: eventId,
        };

        if (teamId) {
          await api.put(`/teams/${teamId}`, teamPayload);
        } else {
          const res = await api.post('/teams', teamPayload);
          teamId = res.data.id;
        }

        const originalTeam = originalTeams.find(t => t.id === teamId);
        const originalUserIds = originalTeam?.team_users?.map(tu => tu.user_id) || [];
        const currentUserIds = team.team_users.map(tu => tu.user_id);

        const usersToAdd = currentUserIds.filter(uid => !originalUserIds.includes(uid));
        for (const uid of usersToAdd) {
          try {
            await api.post('/team-users', { team_id: teamId, user_id: uid });
          } catch (e) {
            console.warn(`Failed to add user ${uid} to team ${teamId}`, e);
          }
        }

        const usersToRemove = originalUserIds.filter(uid => !currentUserIds.includes(uid));
        for (const uid of usersToRemove) {
          try {
            await api.delete(`/team-users/${teamId}/${uid}`);
          } catch (e: any) {
            // Check for 409 Conflict (member has financial records)
            if (e.response?.status === 409) {
              const userName = users.value.find(u => u.id === uid)?.name || 'This member';
              await Swal.fire({
                title: 'Unable to Remove Member',
                text: e.response?.data?.error || `${userName} has processed financial records and cannot be removed.`,
                icon: 'warning',
                confirmButtonText: 'OK',
                buttonsStyling: false,
                customClass: {
                  popup: 'rounded-2xl shadow-2xl',
                  confirmButton: 'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
                },
              });
              // Refresh events to restore correct state
              await fetchEvents();
              isSaving.value = false;
              return; // Abort the save operation
            }
            console.warn(`Failed to remove user ${uid} from team ${teamId}`, e);
          }
        }
      }

    } else {
      const res = await api.post('/events', eventPayload);
      eventId = res.data.id;

      for (const team of form.value.teams) {
        const teamPayload = {
          name: team.name,
          budget: team.budget,
          event_id: eventId,
        };
        const teamRes = await api.post('/teams', teamPayload);
        const teamId = teamRes.data.id;

        for (const tu of team.team_users) {
          await api.post('/team-users', { team_id: teamId, user_id: tu.user_id });
        }
      }
    }

    await fetchEvents();

    if (showEditPanel.value) {
      showEditPanel.value = false;
      successMessage.value = 'Changes saved successfully!';
      setTimeout(() => {
        successMessage.value = '';
      }, 3000);
    } else {
      closeModal();
      successMessage.value = 'Event created successfully!';
      setTimeout(() => {
        successMessage.value = '';
      }, 3000);
    }
  } catch (err) {
    console.error('Failed to save event', err);
    alert('Failed to save, please try again later.');
  } finally {
    isSaving.value = false;
  }
}

// Go back confirmation
function confirmGoBack() {
  if (!canEdit.value) {
    executeGoBack();
    return;
  }
  showBackConfirm.value = true;
}

function cancelGoBack() {
  showBackConfirm.value = false;
}

function executeGoBack() {
  showBackConfirm.value = false;
  showEditPanel.value = false;
  activeTab.value = 'teams';
  memberSearch.value = '';
}

// Team delete confirmation
function confirmDeleteTeam(index: number) {
  teamToDelete.value = index;
  showTeamDeleteConfirm.value = true;
}

function cancelDeleteTeam() {
  showTeamDeleteConfirm.value = false;
  teamToDelete.value = null;
}

function executeDeleteTeam() {
  if (teamToDelete.value !== null) {
    form.value.teams.splice(teamToDelete.value, 1);
  }
  showTeamDeleteConfirm.value = false;
  teamToDelete.value = null;
}

// User settings
function toggleUserSettings(userId: number) {
  showUserSettings.value = showUserSettings.value === userId ? null : userId;
}

function removeUserFromEvent(userId: number) {
  // Collect all teams the user belongs to
  const teamsToProcess: Array<{teamIndex: number, teamId: number | undefined}> = [];
  
  form.value.teams.forEach((team, index) => {
    if (team.team_users && team.team_users.some(tu => tu.user_id === userId)) {
      teamsToProcess.push({ teamIndex: index, teamId: team.id });
    }
  });

  // Step 1: Check if ANY team has blocking reimbursements (check all first)
  for (const item of teamsToProcess) {
    if (item.teamId && hasBlockingReimbursements(userId, item.teamId)) {
      const userName = users.value.find(u => u.id === userId)?.name || 'This user';
      Swal.fire({
        title: 'Unable to Remove Member',
        text: `${userName} has Approved or Paid reimbursements. Please revert these records before removing the member.`,
        icon: 'warning',
        confirmButtonText: 'OK',
        buttonsStyling: false,
        customClass: {
          popup: 'rounded-2xl shadow-2xl',
          confirmButton: 'px-6 py-3 rounded-xl bg-blue-600 text-white font-semibold hover:bg-blue-700',
        },
      });
      showUserSettings.value = null;
      return; // Abort entire removal
    }
  }

  // Step 2: No blocking records found, update local state for all teams
  // Actual DB sync happens when user clicks "Save Changes"
  for (const item of teamsToProcess) {
    const team = form.value.teams[item.teamIndex];
    if (!team) continue;
    if (team.team_users) {
      team.team_users = team.team_users.filter(tu => tu.user_id !== userId);
    }
  }
  
  showUserSettings.value = null;
}

// Add member to event (adds to first available team, or shows a message)
function addMemberToEvent(userId: number) {
  // Add user to the first team if it exists
  if (form.value.teams.length > 0) {
    const team = form.value.teams[0];
    if (team) {
      if (!team.team_users) team.team_users = [];
      if (!team.team_users.some(tu => tu.user_id === userId)) {
        team.team_users.push({
          team_id: team.id || 0,
          user_id: userId,
        });
      }
    }
  } else {
    // No teams yet, create a default team with this user
    form.value.teams.push({
      name: 'Default Team',
      budget: 0,
      team_users: [{
        team_id: 0,
        user_id: userId,
      }]
    });
  }
  showAddMemberModal.value = false;
}

// Delete confirmation
const showDeleteConfirm = ref(false);
const eventToDelete = ref<Event | null>(null);

function confirmDeleteEvent(event: Event) {
  eventToDelete.value = event;
  showDeleteConfirm.value = true;
}

function cancelDelete() {
  showDeleteConfirm.value = false;
  eventToDelete.value = null;
}

async function executeDelete() {
  if (!eventToDelete.value) return;
  
  try {
    await api.delete(`/events/${eventToDelete.value.id}`);
    await fetchEvents();
    successMessage.value = 'Event deleted successfully!';
    setTimeout(() => {
      successMessage.value = '';
    }, 3000);
  } catch (err) {
    console.error('Failed to delete event', err);
    alert('Failed to delete.');
  } finally {
    showDeleteConfirm.value = false;
    eventToDelete.value = null;
  }
}
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.line-clamp-2 {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
